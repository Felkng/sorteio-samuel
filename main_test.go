package main

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sorteio_samuel/internal/auth"
	"sorteio_samuel/internal/database"
	"sorteio_samuel/internal/mercadopago"
	"sorteio_samuel/internal/raffle"
	"sorteio_samuel/internal/whatsapp"

	"github.com/gin-gonic/gin"
)

func setupMockMPServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer APP_USR-TEST-TOKEN" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"invalid token"}`))
			return
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/payments":
			var req mercadopago.CreatePixPaymentRequest
			_ = json.NewDecoder(r.Body).Decode(&req)

			w.WriteHeader(http.StatusCreated)
			resp := mercadopago.PixPaymentResponse{
				ID:                99887766,
				Status:            "pending",
				StatusDetail:      "pending_waiting_transfer",
				TransactionAmount: req.TransactionAmount,
				Description:       req.Description,
				PaymentMethodID:   "pix",
				ExternalReference: req.ExternalReference,
				PointOfInteraction: mercadopago.PointOfInteraction{
					Type: "PIX",
					TransactionData: mercadopago.TransactionData{
						QRCode:       "00020126580014br.gov.bcb.pix.payments.77",
						QRCodeBase64: "iVBORw0KGgoAAAANSUhEUg==",
						TicketURL:    "https://www.mercadopago.com.br/payments/99887766/ticket",
					},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)

		case r.Method == http.MethodGet && r.URL.Path == "/v1/payments/99887766":
			w.WriteHeader(http.StatusOK)
			resp := mercadopago.PixPaymentResponse{
				ID:                99887766,
				Status:            "approved",
				StatusDetail:      "accredited",
				TransactionAmount: 1.00,
				PaymentMethodID:   "pix",
				ExternalReference: "raffle_number_77",
			}
			_ = json.NewEncoder(w).Encode(resp)

		case r.Method == http.MethodPost && r.URL.Path == "/users/123456/stores":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": 1234567, "name": "Loja Instore", "external_id": "LOJ001"}`))

		case r.Method == http.MethodPost && r.URL.Path == "/v2/pos":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id": 7654321, "name": "POS-001", "store_id": "1234567", "qr_response": {"qr_code": "000201010212"}}`))

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func registerTestUser(t *testing.T, router *gin.Engine) string {
	t.Helper()
	body := `{"name":"Participante Teste","cpf":"529.982.247-25","whatsapp":"11999998888","email":"participante@exemplo.com","password":"secret123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("esperava 201 no cadastro, recebeu %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Token == "" {
		t.Fatalf("esperava token JWT não vazio no cadastro")
	}
	return resp.Token
}

func TestPixPaymentsAndWebhookFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockMP := setupMockMPServer(t)
	defer mockMP.Close()

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "https://example.com/api/webhooks/mercadopago")
	mpClient.BaseURL = mockMP.URL

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	repo, err := database.NewSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("erro ao criar repo sqlite: %v", err)
	}
	defer repo.Close()

	srv := NewServer(mpClient, repo, "unit-test-secret")
	router := srv.SetupRouter()

	// 0. Tentar gerar PIX sem login deve retornar 401 Unauthorized
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/payments/pix", bytes.NewBufferString(`{"number": 77}`))
	unauthReq.Header.Set("Content-Type", "application/json")
	wUnauth := httptest.NewRecorder()
	router.ServeHTTP(wUnauth, unauthReq)
	if wUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401 ao tentar gerar PIX sem login, recebeu %d", wUnauth.Code)
	}

	// 1. Cadastrar usuário e escolher o número 77 autenticado (sem enviar email/whatsapp no body!)
	token := registerTestUser(t, router)
	payReqBody := `{"number": 77}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/pix", bytes.NewBufferString(payReqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("esperava status 201 no POST /api/payments/pix, recebeu %d: %s", w.Code, w.Body.String())
	}

	// Tentar escolher o mesmo número 77 novamente deve retornar 409 Conflict
	reqDuplicate := httptest.NewRequest(http.MethodPost, "/api/payments/pix", bytes.NewBufferString(payReqBody))
	reqDuplicate.Header.Set("Content-Type", "application/json")
	reqDuplicate.Header.Set("Authorization", "Bearer "+token)
	wDup := httptest.NewRecorder()
	router.ServeHTTP(wDup, reqDuplicate)
	if wDup.Code != http.StatusConflict {
		t.Fatalf("esperava status 409 ao reservar número já pendente, recebeu %d", wDup.Code)
	}

	// 2. Simular o Webhook do Mercado Pago confirmando o Payment 99887766
	webhookPayBody := `{"action": "payment.updated", "type": "payment", "data": {"id": "99887766"}}`
	reqWebhook := httptest.NewRequest(http.MethodPost, "/api/webhooks/mercadopago", bytes.NewBufferString(webhookPayBody))
	reqWebhook.Header.Set("Content-Type", "application/json")
	wWebhook := httptest.NewRecorder()
	router.ServeHTTP(wWebhook, reqWebhook)

	if wWebhook.Code != http.StatusOK {
		t.Fatalf("esperava status 200 no webhook de payment, recebeu %d: %s", wWebhook.Code, wWebhook.Body.String())
	}

	// 3. Verificar em GET /api/numbers se o número 77 está com status "paid" e dados do usuário logado
	reqList := httptest.NewRequest(http.MethodGet, "/api/numbers", nil)
	wList := httptest.NewRecorder()
	router.ServeHTTP(wList, reqList)

	var listResp struct {
		Tickets []raffle.TicketView `json:"tickets"`
	}
	if err := json.Unmarshal(wList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("erro ao decodificar /api/numbers: %v", err)
	}

	found77 := false
	for _, tk := range listResp.Tickets {
		if tk.Number == 77 {
			found77 = true
			if tk.Status != raffle.StatusPaid {
				t.Errorf("esperava número 77 com status 'paid', mas obteve: %+v", tk)
			}
			if tk.Amount != 1.00 {
				t.Errorf("esperava valor de 1.00, mas obteve %f", tk.Amount)
			}
			if tk.BuyerWhatsApp != "11999998888" {
				t.Errorf("esperava whatsapp '11999998888', obteve '%s'", tk.BuyerWhatsApp)
			}
		}
	}
	if !found77 {
		t.Fatalf("número 77 não foi encontrado na listagem")
	}

	// 4. Testar criação de Loja (POST /api/stores)
	reqStore := httptest.NewRequest(http.MethodPost, "/api/stores", nil)
	wStore := httptest.NewRecorder()
	router.ServeHTTP(wStore, reqStore)
	if wStore.Code != http.StatusCreated {
		t.Fatalf("esperava status 201 no POST /api/stores, recebeu %d: %s", wStore.Code, wStore.Body.String())
	}
}

func TestPhase1LandingAndRafflesEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "phase1.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo sqlite: %v", err)
	}
	defer repo.Close()

	srv := NewServer(mpClient, repo, "unit-test-secret")
	router := srv.SetupRouter()

	reqLanding := httptest.NewRequest(http.MethodGet, "/api/landing", nil)
	wLanding := httptest.NewRecorder()
	router.ServeHTTP(wLanding, reqLanding)
	if wLanding.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/landing, recebeu %d: %s", wLanding.Code, wLanding.Body.String())
	}

	reqRaffles := httptest.NewRequest(http.MethodGet, "/api/raffles", nil)
	wRaffles := httptest.NewRecorder()
	router.ServeHTTP(wRaffles, reqRaffles)
	if wRaffles.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/raffles, recebeu %d", wRaffles.Code)
	}
	var rafflesResp struct {
		Active   []raffle.Raffle `json:"active"`
		Finished []raffle.Raffle `json:"finished"`
	}
	_ = json.Unmarshal(wRaffles.Body.Bytes(), &rafflesResp)
	if len(rafflesResp.Active) != 2 || len(rafflesResp.Finished) != 1 {
		t.Fatalf("esperava 2 sorteios ativos e 1 encerrado, obteve active=%d finished=%d", len(rafflesResp.Active), len(rafflesResp.Finished))
	}

	reqDetail := httptest.NewRequest(http.MethodGet, "/api/raffles/raffle-samuel-01", nil)
	wDetail := httptest.NewRecorder()
	router.ServeHTTP(wDetail, reqDetail)
	if wDetail.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/raffles/raffle-samuel-01, recebeu %d", wDetail.Code)
	}

	reqNotFound := httptest.NewRequest(http.MethodGet, "/api/raffles/nao-existe", nil)
	wNotFound := httptest.NewRecorder()
	router.ServeHTTP(wNotFound, reqNotFound)
	if wNotFound.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 para sorteio inexistente, recebeu %d", wNotFound.Code)
	}
}

func TestPhase2AuthAndProfileEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "phase2.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo sqlite: %v", err)
	}
	defer repo.Close()

	srv := NewServer(mpClient, repo, "phase2-secret")
	router := srv.SetupRouter()

	// 1. Cadastro com CPF inválido -> 400
	badCPF := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"name":"Teste","cpf":"11111111111","whatsapp":"11999998888","email":"a@b.com","password":"secret123"}`))
	badCPF.Header.Set("Content-Type", "application/json")
	wBad := httptest.NewRecorder()
	router.ServeHTTP(wBad, badCPF)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para CPF inválido, recebeu %d", wBad.Code)
	}

	// 2. Cadastro válido
	token := registerTestUser(t, router)

	// 3. Login por CPF formatado
	loginCPF := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"529.982.247-25","password":"secret123"}`))
	loginCPF.Header.Set("Content-Type", "application/json")
	wLoginCPF := httptest.NewRecorder()
	router.ServeHTTP(wLoginCPF, loginCPF)
	if wLoginCPF.Code != http.StatusOK {
		t.Fatalf("esperava 200 no login por CPF, recebeu %d: %s", wLoginCPF.Code, wLoginCPF.Body.String())
	}

	// 4. Login por E-mail
	loginEmail := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"participante@exemplo.com","password":"secret123"}`))
	loginEmail.Header.Set("Content-Type", "application/json")
	wLoginEmail := httptest.NewRecorder()
	router.ServeHTTP(wLoginEmail, loginEmail)
	if wLoginEmail.Code != http.StatusOK {
		t.Fatalf("esperava 200 no login por E-mail, recebeu %d", wLoginEmail.Code)
	}

	// 5. GET /api/me autenticado
	reqMe := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+token)
	wMe := httptest.NewRecorder()
	router.ServeHTTP(wMe, reqMe)
	if wMe.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/me, recebeu %d", wMe.Code)
	}

	// 6. PUT /api/me atualizando nome e whatsapp
	reqUpdate := httptest.NewRequest(http.MethodPut, "/api/me", bytes.NewBufferString(`{"name":"Participante Atualizado","email":"participante@exemplo.com","whatsapp":"11977776666"}`))
	reqUpdate.Header.Set("Content-Type", "application/json")
	reqUpdate.Header.Set("Authorization", "Bearer "+token)
	wUpdate := httptest.NewRecorder()
	router.ServeHTTP(wUpdate, reqUpdate)
	if wUpdate.Code != http.StatusOK {
		t.Fatalf("esperava 200 em PUT /api/me, recebeu %d: %s", wUpdate.Code, wUpdate.Body.String())
	}

	// 7. PUT /api/me/password alterando senha e validando novo login
	reqPass := httptest.NewRequest(http.MethodPut, "/api/me/password", bytes.NewBufferString(`{"current_password":"secret123","new_password":"novaSenha456"}`))
	reqPass.Header.Set("Content-Type", "application/json")
	reqPass.Header.Set("Authorization", "Bearer "+token)
	wPass := httptest.NewRecorder()
	router.ServeHTTP(wPass, reqPass)
	if wPass.Code != http.StatusOK {
		t.Fatalf("esperava 200 em PUT /api/me/password, recebeu %d: %s", wPass.Code, wPass.Body.String())
	}

	loginNewPass := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"52998224725","password":"novaSenha456"}`))
	loginNewPass.Header.Set("Content-Type", "application/json")
	wNewPass := httptest.NewRecorder()
	router.ServeHTTP(wNewPass, loginNewPass)
	if wNewPass.Code != http.StatusOK {
		t.Fatalf("esperava 200 no login com nova senha, recebeu %d", wNewPass.Code)
	}
}

func TestPhase3MultiRaffleOrdersReceiptsAndAdminValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var lastExternalRef string
	mockMP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/payments":
			var req mercadopago.CreatePixPaymentRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			lastExternalRef = req.ExternalReference
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(mercadopago.PixPaymentResponse{
				ID:                77665544,
				Status:            "pending",
				TransactionAmount: req.TransactionAmount,
				ExternalReference: req.ExternalReference,
				PointOfInteraction: mercadopago.PointOfInteraction{
					TransactionData: mercadopago.TransactionData{
						QRCode:       "000201010212UNIFIEDPIX",
						QRCodeBase64: "iVBORw0KGgoAAAANSUhEUg==",
					},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/payments/77665544":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(mercadopago.PixPaymentResponse{
				ID:                77665544,
				Status:            "approved",
				ExternalReference: lastExternalRef,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockMP.Close()

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	mpClient.BaseURL = mockMP.URL

	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "phase3.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo sqlite: %v", err)
	}
	defer repo.Close()

	jwtSecret := "phase3-jwt-secret"
	hmacSecret := "phase3-hmac-secret"
	srv := NewServer(mpClient, repo, jwtSecret, hmacSecret)
	router := srv.SetupRouter()

	// 1. Registrar comprador comum
	userToken := registerTestUser(t, router)

	// 2. Criar pedido multi-números no sorteio fixo (raffle-samuel-01)
	reqFixed := httptest.NewRequest(http.MethodPost, "/api/raffles/raffle-samuel-01/orders", bytes.NewBufferString(`{"numbers":[3,7,12]}`))
	reqFixed.Header.Set("Content-Type", "application/json")
	reqFixed.Header.Set("Authorization", "Bearer "+userToken)
	wFixed := httptest.NewRecorder()
	router.ServeHTTP(wFixed, reqFixed)
	if wFixed.Code != http.StatusCreated {
		t.Fatalf("esperava 201 no pedido multi-números, recebeu %d: %s", wFixed.Code, wFixed.Body.String())
	}

	var orderResp struct {
		Order   raffle.Order          `json:"order"`
		Tickets []raffle.RaffleTicket `json:"tickets"`
	}
	_ = json.Unmarshal(wFixed.Body.Bytes(), &orderResp)
	if orderResp.Order.Quantity != 3 || orderResp.Order.TotalAmount != 3.00 || len(orderResp.Tickets) != 3 {
		t.Fatalf("esperava 3 bilhetes e total 3.00, obteve: %+v", orderResp)
	}

	// 3. Conflito parcial [7, 13] -> 409 Conflict
	reqConflict := httptest.NewRequest(http.MethodPost, "/api/raffles/raffle-samuel-01/orders", bytes.NewBufferString(`{"numbers":[7,13]}`))
	reqConflict.Header.Set("Content-Type", "application/json")
	reqConflict.Header.Set("Authorization", "Bearer "+userToken)
	wConflict := httptest.NewRecorder()
	router.ServeHTTP(wConflict, reqConflict)
	if wConflict.Code != http.StatusConflict {
		t.Fatalf("esperava 409 para conflito parcial, recebeu %d", wConflict.Code)
	}

	// 4. Confirmar pedido fixo via Webhook (deve emitir 3 comprovantes HMAC-SHA256)
	reqWh := httptest.NewRequest(http.MethodPost, "/api/webhooks/mercadopago", bytes.NewBufferString(`{"type":"payment","action":"payment.updated","data":{"id":"77665544"}}`))
	reqWh.Header.Set("Content-Type", "application/json")
	wWh := httptest.NewRecorder()
	router.ServeHTTP(wWh, reqWh)
	if wWh.Code != http.StatusOK {
		t.Fatalf("esperava 200 no webhook, recebeu %d: %s", wWh.Code, wWh.Body.String())
	}

	// 5. Consultar status do pedido -> is_paid=true e 3 comprovantes
	reqStatus := httptest.NewRequest(http.MethodGet, "/api/orders/"+orderResp.Order.ID+"/status", nil)
	reqStatus.Header.Set("Authorization", "Bearer "+userToken)
	wStatus := httptest.NewRecorder()
	router.ServeHTTP(wStatus, reqStatus)
	if wStatus.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/orders/:id/status, recebeu %d", wStatus.Code)
	}
	var statusResp struct {
		IsPaid   bool             `json:"is_paid"`
		Receipts []raffle.Receipt `json:"receipts"`
	}
	_ = json.Unmarshal(wStatus.Body.Bytes(), &statusResp)
	if !statusResp.IsPaid || len(statusResp.Receipts) != 3 {
		t.Fatalf("esperava is_paid=true e 3 comprovantes, obteve is_paid=%v receipts=%d", statusResp.IsPaid, len(statusResp.Receipts))
	}

	// 6. Criar pedido no sorteio ilimitado (raffle-samuel-02) com 2 cotas
	reqUnlim := httptest.NewRequest(http.MethodPost, "/api/raffles/raffle-samuel-02/orders", bytes.NewBufferString(`{"quantity":2}`))
	reqUnlim.Header.Set("Content-Type", "application/json")
	reqUnlim.Header.Set("Authorization", "Bearer "+userToken)
	wUnlim := httptest.NewRecorder()
	router.ServeHTTP(wUnlim, reqUnlim)
	if wUnlim.Code != http.StatusCreated {
		t.Fatalf("esperava 201 no pedido ilimitado, recebeu %d: %s", wUnlim.Code, wUnlim.Body.String())
	}

	// 7. Verificar GET /api/me retornando os 3 comprovantes
	reqMe := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+userToken)
	wMe := httptest.NewRecorder()
	router.ServeHTTP(wMe, reqMe)
	var meResp struct {
		Receipts []raffle.Receipt `json:"receipts"`
	}
	_ = json.Unmarshal(wMe.Body.Bytes(), &meResp)
	if len(meResp.Receipts) != 3 {
		t.Fatalf("esperava 3 comprovantes em GET /api/me, obteve %d", len(meResp.Receipts))
	}

	// 8. Validação Admin RBAC: usuário comum recebe 403 Forbidden
	sampleHash := statusResp.Receipts[0].AuthHash
	reqUserVal := httptest.NewRequest(http.MethodGet, "/api/admin/receipts/validate/"+sampleHash, nil)
	reqUserVal.Header.Set("Authorization", "Bearer "+userToken)
	wUserVal := httptest.NewRecorder()
	router.ServeHTTP(wUserVal, reqUserVal)
	if wUserVal.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para usuário comum no validador admin, recebeu %d", wUserVal.Code)
	}

	// 9. Validação Admin RBAC: administrador recebe 200 com valid=true
	adminUser, err := repo.CreateUser(context.Background(), raffle.User{
		Name:         "Admin Samuel",
		CPF:          "11144477735",
		Email:        "admin@samuel.com",
		WhatsApp:     "11900001111",
		PasswordHash: "hashed",
		Role:         raffle.UserRoleAdmin,
	})
	if err != nil {
		t.Fatalf("erro ao criar admin: %v", err)
	}
	adminToken, err := auth.GenerateToken(jwtSecret, adminUser.ID, string(raffle.UserRoleAdmin), time.Hour)
	if err != nil {
		t.Fatalf("erro ao gerar token admin: %v", err)
	}

	reqAdminVal := httptest.NewRequest(http.MethodGet, "/api/admin/receipts/validate/"+sampleHash, nil)
	reqAdminVal.Header.Set("Authorization", "Bearer "+adminToken)
	wAdminVal := httptest.NewRecorder()
	router.ServeHTTP(wAdminVal, reqAdminVal)
	if wAdminVal.Code != http.StatusOK {
		t.Fatalf("esperava 200 para admin no validador, recebeu %d: %s", wAdminVal.Code, wAdminVal.Body.String())
	}
	var valResp raffle.ReceiptValidation
	_ = json.Unmarshal(wAdminVal.Body.Bytes(), &valResp)
	if !valResp.Valid || valResp.Receipt == nil || valResp.Buyer == nil || valResp.Raffle == nil {
		t.Fatalf("esperava comprovante autenticado com dados completos, obteve: %+v", valResp)
	}
}

func TestPhase4AdminPanelEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "phase4.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo sqlite: %v", err)
	}
	defer repo.Close()

	jwtSecret := "phase4-jwt"
	hmacSecret := "phase4-hmac"
	srv := NewServer(mpClient, repo, jwtSecret, hmacSecret)
	router := srv.SetupRouter()

	userToken := registerTestUser(t, router)

	// 1. Usuário comum recebe 403 Forbidden no dashboard admin
	reqForbid := httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	reqForbid.Header.Set("Authorization", "Bearer "+userToken)
	wForbid := httptest.NewRecorder()
	router.ServeHTTP(wForbid, reqForbid)
	if wForbid.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para usuário comum em /api/admin/dashboard, recebeu %d", wForbid.Code)
	}

	// Criar token admin
	adminUser, err := repo.CreateUser(context.Background(), raffle.User{
		Name:         "Admin Samuel",
		CPF:          "11144477735",
		Email:        "admin@sorteiosamuel.com",
		WhatsApp:     "11999990000",
		PasswordHash: "hashed",
		Role:         raffle.UserRoleAdmin,
	})
	if err != nil {
		t.Fatalf("erro ao criar admin: %v", err)
	}
	adminToken, _ := auth.GenerateToken(jwtSecret, adminUser.ID, string(raffle.UserRoleAdmin), time.Hour)

	// 2. Criar novo sorteio via POST /api/admin/raffles
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/admin/raffles", bytes.NewBufferString(`{
		"title":"Sorteio Admin Teste",
		"description":"Rifa criada no painel",
		"ticket_price":2.00,
		"range_mode":"fixed",
		"range_start":1,
		"range_end":20,
		"status":"active"
	}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Authorization", "Bearer "+adminToken)
	wCreate := httptest.NewRecorder()
	router.ServeHTTP(wCreate, reqCreate)
	if wCreate.Code != http.StatusCreated {
		t.Fatalf("esperava 201 em POST /api/admin/raffles, recebeu %d: %s", wCreate.Code, wCreate.Body.String())
	}
	var createResp struct {
		Raffle raffle.Raffle `json:"raffle"`
	}
	_ = json.Unmarshal(wCreate.Body.Bytes(), &createResp)

	// 3. Registrar venda física em POST /api/admin/raffles/:id/physical-sale
	reqPhys := httptest.NewRequest(http.MethodPost, "/api/admin/raffles/"+createResp.Raffle.ID+"/physical-sale", bytes.NewBufferString(`{
		"buyer":{"name":"Ana Presencial","cpf":"11144477735","email":"ana@fisico.com","whatsapp":"11988881111"},
		"numbers":[2,5]
	}`))
	reqPhys.Header.Set("Content-Type", "application/json")
	reqPhys.Header.Set("Authorization", "Bearer "+adminToken)
	wPhys := httptest.NewRecorder()
	router.ServeHTTP(wPhys, reqPhys)
	if wPhys.Code != http.StatusCreated {
		t.Fatalf("esperava 201 na venda física, recebeu %d: %s", wPhys.Code, wPhys.Body.String())
	}

	// 4. Consultar dashboard financeiro
	reqDash := httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
	reqDash.Header.Set("Authorization", "Bearer "+adminToken)
	wDash := httptest.NewRecorder()
	router.ServeHTTP(wDash, reqDash)
	if wDash.Code != http.StatusOK {
		t.Fatalf("esperava 200 no dashboard admin, recebeu %d", wDash.Code)
	}
	var dashResp raffle.AdminDashboard
	_ = json.Unmarshal(wDash.Body.Bytes(), &dashResp)
	if dashResp.PhysicalRevenue != 4.00 || dashResp.TotalTicketsPaid != 2 {
		t.Fatalf("dashboard inesperado: %+v", dashResp)
	}

	// 5. Encerrar e apurar vencedor via POST /api/admin/raffles/:id/draw
	reqDraw := httptest.NewRequest(http.MethodPost, "/api/admin/raffles/"+createResp.Raffle.ID+"/draw", bytes.NewBufferString(`{
		"method":"physical_external",
		"external_number":5,
		"notes":"Loteria Federal"
	}`))
	reqDraw.Header.Set("Content-Type", "application/json")
	reqDraw.Header.Set("Authorization", "Bearer "+adminToken)
	wDraw := httptest.NewRecorder()
	router.ServeHTTP(wDraw, reqDraw)
	if wDraw.Code != http.StatusOK {
		t.Fatalf("esperava 200 na apuração, recebeu %d: %s", wDraw.Code, wDraw.Body.String())
	}
	var drawResp raffle.DrawResult
	_ = json.Unmarshal(wDraw.Body.Bytes(), &drawResp)
	if drawResp.WinnerNumber != 5 || drawResp.Raffle.Status != raffle.RaffleStatusDrawn {
		t.Fatalf("apuração inesperada: %+v", drawResp)
	}

	// 6. Listar e editar usuário (incluindo CPF) via PUT /api/admin/users/:id
	reqListUsers := httptest.NewRequest(http.MethodGet, "/api/admin/users?q=participante", nil)
	reqListUsers.Header.Set("Authorization", "Bearer "+adminToken)
	wListUsers := httptest.NewRecorder()
	router.ServeHTTP(wListUsers, reqListUsers)
	if wListUsers.Code != http.StatusOK {
		t.Fatalf("esperava 200 em GET /api/admin/users, recebeu %d", wListUsers.Code)
	}
	var usersResp struct {
		Users []raffle.User `json:"users"`
	}
	_ = json.Unmarshal(wListUsers.Body.Bytes(), &usersResp)
	if len(usersResp.Users) == 0 {
		t.Fatalf("esperava ao menos 1 usuário na busca")
	}
	targetID := usersResp.Users[0].ID

	// CPF inválido -> 400
	reqBadCPF := httptest.NewRequest(http.MethodPut, "/api/admin/users/"+targetID, bytes.NewBufferString(`{
		"name":"Nome Editado","cpf":"11111111111","email":"edit@teste.com","whatsapp":"11988887777","role":"user"
	}`))
	reqBadCPF.Header.Set("Content-Type", "application/json")
	reqBadCPF.Header.Set("Authorization", "Bearer "+adminToken)
	wBadCPF := httptest.NewRecorder()
	router.ServeHTTP(wBadCPF, reqBadCPF)
	if wBadCPF.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para CPF inválido, recebeu %d", wBadCPF.Code)
	}

	// Atualização válida alterando CPF -> 200
	reqEditUser := httptest.NewRequest(http.MethodPut, "/api/admin/users/"+targetID, bytes.NewBufferString(`{
		"name":"Participante Corrigido","cpf":"153.509.460-56","email":"corrigido@teste.com","whatsapp":"(11) 97777-8888","role":"user"
	}`))
	reqEditUser.Header.Set("Content-Type", "application/json")
	reqEditUser.Header.Set("Authorization", "Bearer "+adminToken)
	wEditUser := httptest.NewRecorder()
	router.ServeHTTP(wEditUser, reqEditUser)
	if wEditUser.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao editar usuário como admin, recebeu %d: %s", wEditUser.Code, wEditUser.Body.String())
	}
	var editUserResp struct {
		User raffle.User `json:"user"`
	}
	_ = json.Unmarshal(wEditUser.Body.Bytes(), &editUserResp)
	if editUserResp.User.CPF != "15350946056" || editUserResp.User.Name != "Participante Corrigido" {
		t.Fatalf("dados do usuário não foram atualizados corretamente: %+v", editUserResp.User)
	}
}

func TestAdminUploadMediaEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "upload.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo: %v", err)
	}
	defer repo.Close()

	jwtSecret := "upload-jwt"
	srv := NewServer(mpClient, repo, jwtSecret)
	srv.uploadsDir = filepath.Join(tmpDir, "uploads")
	router := srv.SetupRouter()

	adminUser, _ := repo.CreateUser(context.Background(), raffle.User{
		Name: "Admin", CPF: "11144477735", Email: "admin@up.com", WhatsApp: "11999990000", PasswordHash: "h", Role: raffle.UserRoleAdmin,
	})
	adminToken, _ := auth.GenerateToken(jwtSecret, adminUser.ID, string(raffle.UserRoleAdmin), time.Hour)

	// 1. Upload válido de PNG (assinatura mágica PNG)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", "premio.png")
	_, _ = part.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01"))
	_ = mw.Close()

	reqUp := httptest.NewRequest(http.MethodPost, "/api/admin/uploads", &body)
	reqUp.Header.Set("Content-Type", mw.FormDataContentType())
	reqUp.Header.Set("Authorization", "Bearer "+adminToken)
	wUp := httptest.NewRecorder()
	router.ServeHTTP(wUp, reqUp)
	if wUp.Code != http.StatusCreated {
		t.Fatalf("esperava 201 no upload PNG, recebeu %d: %s", wUp.Code, wUp.Body.String())
	}

	var upResp struct {
		URL  string `json:"url"`
		Type string `json:"type"`
	}
	_ = json.Unmarshal(wUp.Body.Bytes(), &upResp)
	if upResp.Type != "image" || upResp.URL == "" {
		t.Fatalf("resposta de upload inesperada: %+v", upResp)
	}

	// 2. Arquivo servido em GET /uploads/...
	reqGet := httptest.NewRequest(http.MethodGet, upResp.URL, nil)
	wGet := httptest.NewRecorder()
	router.ServeHTTP(wGet, reqGet)
	if wGet.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao servir arquivo em %s, recebeu %d", upResp.URL, wGet.Code)
	}

	// 3. Rejeitar arquivo de texto simples (não imagem/vídeo) -> 400
	var badBody bytes.Buffer
	mwBad := multipart.NewWriter(&badBody)
	partBad, _ := mwBad.CreateFormFile("file", "script.txt")
	_, _ = partBad.Write([]byte("apenas texto comum"))
	_ = mwBad.Close()

	reqBad := httptest.NewRequest(http.MethodPost, "/api/admin/uploads", &badBody)
	reqBad.Header.Set("Content-Type", mwBad.FormDataContentType())
	reqBad.Header.Set("Authorization", "Bearer "+adminToken)
	wBad := httptest.NewRecorder()
	router.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400 para tipo não suportado, recebeu %d", wBad.Code)
	}
}

func TestPhase5AdminLandingCMSEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "phase5.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo: %v", err)
	}
	defer repo.Close()

	jwtSecret := "phase5-jwt"
	srv := NewServer(mpClient, repo, jwtSecret)
	router := srv.SetupRouter()

	userToken := registerTestUser(t, router)

	// 1. Usuário comum recebe 403 Forbidden
	reqForbid := httptest.NewRequest(http.MethodGet, "/api/admin/landing", nil)
	reqForbid.Header.Set("Authorization", "Bearer "+userToken)
	wForbid := httptest.NewRecorder()
	router.ServeHTTP(wForbid, reqForbid)
	if wForbid.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para usuário comum em /api/admin/landing, recebeu %d", wForbid.Code)
	}

	adminUser, _ := repo.CreateUser(context.Background(), raffle.User{
		Name: "Admin", CPF: "11144477735", Email: "admin@cms.com", WhatsApp: "11999990000", PasswordHash: "h", Role: raffle.UserRoleAdmin,
	})
	adminToken, _ := auth.GenerateToken(jwtSecret, adminUser.ID, string(raffle.UserRoleAdmin), time.Hour)

	// 2. Criar bloco via POST /api/admin/landing
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/admin/landing", bytes.NewBufferString(`{
		"type":"text","title":"Bloco CMS","content":"Conteúdo editável","active":true
	}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Authorization", "Bearer "+adminToken)
	wCreate := httptest.NewRecorder()
	router.ServeHTTP(wCreate, reqCreate)
	if wCreate.Code != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar bloco CMS, recebeu %d: %s", wCreate.Code, wCreate.Body.String())
	}
	var createResp struct {
		Block raffle.LandingBlock `json:"block"`
	}
	_ = json.Unmarshal(wCreate.Body.Bytes(), &createResp)

	// 3. Atualizar bloco via PUT /api/admin/landing/:id
	reqUpd := httptest.NewRequest(http.MethodPut, "/api/admin/landing/"+createResp.Block.ID, bytes.NewBufferString(`{
		"type":"text","title":"Bloco Atualizado","content":"Texto novo","active":true
	}`))
	reqUpd.Header.Set("Content-Type", "application/json")
	reqUpd.Header.Set("Authorization", "Bearer "+adminToken)
	wUpd := httptest.NewRecorder()
	router.ServeHTTP(wUpd, reqUpd)
	if wUpd.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao atualizar bloco CMS, recebeu %d", wUpd.Code)
	}

	// 4. Reordenar blocos via PUT /api/admin/landing/reorder
	reqReorder := httptest.NewRequest(http.MethodPut, "/api/admin/landing/reorder", bytes.NewBufferString(`{"ids":["`+createResp.Block.ID+`"]}`))
	reqReorder.Header.Set("Content-Type", "application/json")
	reqReorder.Header.Set("Authorization", "Bearer "+adminToken)
	wReorder := httptest.NewRecorder()
	router.ServeHTTP(wReorder, reqReorder)
	if wReorder.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao reordenar blocos, recebeu %d", wReorder.Code)
	}

	// 5. Excluir bloco via DELETE /api/admin/landing/:id
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/admin/landing/"+createResp.Block.ID, nil)
	reqDel.Header.Set("Authorization", "Bearer "+adminToken)
	wDel := httptest.NewRecorder()
	router.ServeHTTP(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao excluir bloco CMS, recebeu %d", wDel.Code)
	}
}

type mockWhatsAppService struct {
	connected    bool
	sentReceipts []raffle.Receipt
	sentTexts    []string
}

func (m *mockWhatsAppService) Status() whatsapp.StatusInfo {
	if m.connected {
		return whatsapp.StatusInfo{Status: "connected", Connected: true, Phone: "5511999990000"}
	}
	return whatsapp.StatusInfo{Status: "disconnected", Connected: false}
}
func (m *mockWhatsAppService) Connect(ctx context.Context) error {
	m.connected = true
	return nil
}
func (m *mockWhatsAppService) Disconnect(ctx context.Context) error {
	m.connected = false
	return nil
}
func (m *mockWhatsAppService) SendReceipt(ctx context.Context, rc raffle.Receipt) error {
	m.sentReceipts = append(m.sentReceipts, rc)
	return nil
}
func (m *mockWhatsAppService) SendText(ctx context.Context, phone, message string) error {
	m.sentTexts = append(m.sentTexts, phone+":"+message)
	return nil
}
func (m *mockWhatsAppService) Close() {}

func TestPhase6WhatsAppAutomationEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	tmpDir := t.TempDir()
	repo, err := database.NewSQLiteRepository(filepath.Join(tmpDir, "phase6.db"))
	if err != nil {
		t.Fatalf("erro ao criar repo: %v", err)
	}
	defer repo.Close()

	jwtSecret := "phase6-jwt"
	mockWA := &mockWhatsAppService{connected: false}
	srv := NewServer(mpClient, repo, jwtSecret, "phase6-hmac")
	srv.waService = mockWA
	router := srv.SetupRouter()

	userToken := registerTestUser(t, router)
	adminUser, _ := repo.CreateUser(context.Background(), raffle.User{
		Name: "Admin", CPF: "11144477735", Email: "admin@wa.com", WhatsApp: "11999990000", PasswordHash: "h", Role: raffle.UserRoleAdmin,
	})
	adminToken, _ := auth.GenerateToken(jwtSecret, adminUser.ID, string(raffle.UserRoleAdmin), time.Hour)

	// 1. Usuário comum recebe 403 em /api/admin/whatsapp/status
	reqForbid := httptest.NewRequest(http.MethodGet, "/api/admin/whatsapp/status", nil)
	reqForbid.Header.Set("Authorization", "Bearer "+userToken)
	wForbid := httptest.NewRecorder()
	router.ServeHTTP(wForbid, reqForbid)
	if wForbid.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para usuário comum, recebeu %d", wForbid.Code)
	}

	// 2. Admin conecta WhatsApp
	reqConn := httptest.NewRequest(http.MethodPost, "/api/admin/whatsapp/connect", nil)
	reqConn.Header.Set("Authorization", "Bearer "+adminToken)
	wConn := httptest.NewRecorder()
	router.ServeHTTP(wConn, reqConn)
	if wConn.Code != http.StatusOK || !mockWA.connected {
		t.Fatalf("esperava 200 e conectado, recebeu %d", wConn.Code)
	}

	// 3. Venda física com WhatsApp conectado dispara envio automático em background
	reqPhys := httptest.NewRequest(http.MethodPost, "/api/admin/raffles/raffle-samuel-01/physical-sale", bytes.NewBufferString(`{
		"buyer":{"name":"Comprador WA","cpf":"52998224725","email":"comprador@wa.com","whatsapp":"(11) 98888-7777"},
		"numbers":[11]
	}`))
	reqPhys.Header.Set("Content-Type", "application/json")
	reqPhys.Header.Set("Authorization", "Bearer "+adminToken)
	wPhys := httptest.NewRecorder()
	router.ServeHTTP(wPhys, reqPhys)
	if wPhys.Code != http.StatusCreated {
		t.Fatalf("esperava 201 na venda física, recebeu %d: %s", wPhys.Code, wPhys.Body.String())
	}
	var physResp struct {
		Receipts []raffle.Receipt `json:"receipts"`
	}
	_ = json.Unmarshal(wPhys.Body.Bytes(), &physResp)

	// Aguardar goroutine assíncrona concluir e gravar status 'sent'
	time.Sleep(150 * time.Millisecond)
	rcDB, _ := repo.GetReceiptByID(context.Background(), physResp.Receipts[0].ID)
	if rcDB == nil || rcDB.WhatsAppStatus != "sent" {
		t.Fatalf("esperava whatsapp_status='sent' após disparo automático, obteve: %+v", rcDB)
	}

	// 4. Testar envio de mensagem de teste e reenvio manual
	reqTest := httptest.NewRequest(http.MethodPost, "/api/admin/whatsapp/test", bytes.NewBufferString(`{"phone":"11988887777","message":"Olá teste"}`))
	reqTest.Header.Set("Content-Type", "application/json")
	reqTest.Header.Set("Authorization", "Bearer "+adminToken)
	wTest := httptest.NewRecorder()
	router.ServeHTTP(wTest, reqTest)
	if wTest.Code != http.StatusOK || len(mockWA.sentTexts) != 1 {
		t.Fatalf("esperava 200 no teste de envio, recebeu %d", wTest.Code)
	}

	reqResend := httptest.NewRequest(http.MethodPost, "/api/admin/whatsapp/resend/"+physResp.Receipts[0].ID, nil)
	reqResend.Header.Set("Authorization", "Bearer "+adminToken)
	wResend := httptest.NewRecorder()
	router.ServeHTTP(wResend, reqResend)
	if wResend.Code != http.StatusOK {
		t.Fatalf("esperava 200 no reenvio, recebeu %d: %s", wResend.Code, wResend.Body.String())
	}
}

func TestAdminDeleteRaffleEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo, err := database.NewSQLiteRepository(filepath.Join(t.TempDir(), "test_delete_raffle.db"))
	if err != nil {
		t.Fatalf("erro criando sqlite: %v", err)
	}
	defer repo.Close()

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	srv := NewServer(mpClient, repo, "test-jwt-secret", "test-hmac-secret")
	srv.waService = &mockWhatsAppService{connected: false}
	router := srv.SetupRouter()

	adminUser, _ := repo.CreateUser(context.Background(), raffle.User{
		ID:           "admin-del-1",
		Name:         "Admin Delete",
		CPF:          "11144477735",
		Email:        "admin-del@example.com",
		WhatsApp:     "11999990000",
		PasswordHash: "hashed",
		Role:         raffle.UserRoleAdmin,
	})
	adminToken, _ := auth.GenerateToken("test-jwt-secret", adminUser.ID, string(adminUser.Role), 24*time.Hour)

	normalUser, _ := repo.CreateUser(context.Background(), raffle.User{
		ID:           "user-del-1",
		Name:         "User Comum",
		CPF:          "52998224725",
		Email:        "user-del@example.com",
		WhatsApp:     "11988881111",
		PasswordHash: "hashed",
		Role:         raffle.UserRoleUser,
	})
	userToken, _ := auth.GenerateToken("test-jwt-secret", normalUser.ID, string(normalUser.Role), 24*time.Hour)

	// 1. Criar sorteio + venda física vinculada (gera pedido, bilhete e comprovante)
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/admin/raffles", bytes.NewBufferString(`{
		"title": "Sorteio Temporário",
		"ticket_price": 5.0,
		"range_mode": "fixed",
		"range_start": 1,
		"range_end": 50,
		"status": "active"
	}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Authorization", "Bearer "+adminToken)
	wCreate := httptest.NewRecorder()
	router.ServeHTTP(wCreate, reqCreate)
	if wCreate.Code != http.StatusCreated {
		t.Fatalf("esperava 201 criando sorteio, recebeu %d: %s", wCreate.Code, wCreate.Body.String())
	}
	var createResp struct {
		Raffle raffle.Raffle `json:"raffle"`
	}
	_ = json.Unmarshal(wCreate.Body.Bytes(), &createResp)
	raffleID := createResp.Raffle.ID

	reqPhys := httptest.NewRequest(http.MethodPost, "/api/admin/raffles/"+raffleID+"/physical-sale", bytes.NewBufferString(`{
		"buyer": {"user_id": "user-del-1"},
		"numbers": [7]
	}`))
	reqPhys.Header.Set("Content-Type", "application/json")
	reqPhys.Header.Set("Authorization", "Bearer "+adminToken)
	wPhys := httptest.NewRecorder()
	router.ServeHTTP(wPhys, reqPhys)
	if wPhys.Code != http.StatusCreated {
		t.Fatalf("esperava 201 na venda física, recebeu %d: %s", wPhys.Code, wPhys.Body.String())
	}

	// 2. Usuário comum recebe 403 Forbidden
	reqForbidden := httptest.NewRequest(http.MethodDelete, "/api/admin/raffles/"+raffleID, nil)
	reqForbidden.Header.Set("Authorization", "Bearer "+userToken)
	wForbidden := httptest.NewRecorder()
	router.ServeHTTP(wForbidden, reqForbidden)
	if wForbidden.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para usuário comum, recebeu %d", wForbidden.Code)
	}

	// 3. Admin apaga o sorteio com sucesso (200)
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/admin/raffles/"+raffleID, nil)
	reqDel.Header.Set("Authorization", "Bearer "+adminToken)
	wDel := httptest.NewRecorder()
	router.ServeHTTP(wDel, reqDel)
	if wDel.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao apagar sorteio, recebeu %d: %s", wDel.Code, wDel.Body.String())
	}

	// 4. Sorteio e comprovantes vinculados não existem mais
	rfAfter, _ := repo.GetRaffleByID(context.Background(), raffleID)
	if rfAfter != nil {
		t.Fatalf("esperava sorteio removido do banco, ainda existe: %+v", rfAfter)
	}
	rcsAfter, _ := repo.ListReceiptsByUser(context.Background(), normalUser.ID)
	if len(rcsAfter) != 0 {
		t.Fatalf("esperava 0 comprovantes restantes do sorteio apagado, obteve %d", len(rcsAfter))
	}

	// 5. Segunda tentativa de exclusão retorna 404
	reqDelAgain := httptest.NewRequest(http.MethodDelete, "/api/admin/raffles/"+raffleID, nil)
	reqDelAgain.Header.Set("Authorization", "Bearer "+adminToken)
	wDelAgain := httptest.NewRecorder()
	router.ServeHTTP(wDelAgain, reqDelAgain)
	if wDelAgain.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 ao apagar sorteio inexistente, recebeu %d", wDelAgain.Code)
	}
}

func TestCreateRaffleOrder_MercadoPagoErrorCancelsReservationAndFormatsError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo, err := database.NewSQLiteRepository(filepath.Join(t.TempDir(), "test_mp_err.db"))
	if err != nil {
		t.Fatalf("erro criando sqlite: %v", err)
	}
	defer repo.Close()

	mockMP := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"cause":[{"code":13253,"description":"Error in Financial Identity Use Case"}],"error":"bad_request","message":"Collector user without key enabled for QR rendernull","status":400}`))
	}))
	defer mockMP.Close()

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "")
	mpClient.BaseURL = mockMP.URL
	srv := NewServer(mpClient, repo, "test-jwt-secret", "test-hmac-secret")
	router := srv.SetupRouter()

	user, _ := repo.CreateUser(context.Background(), raffle.User{
		ID:           "user-mp-err-1",
		Name:         "Comprador Teste",
		CPF:          "52998224725",
		Email:        "comprador@example.com",
		WhatsApp:     "11988881111",
		PasswordHash: "hashed",
		Role:         raffle.UserRoleUser,
	})
	token, _ := auth.GenerateToken("test-jwt-secret", user.ID, string(user.Role), 24*time.Hour)

	req := httptest.NewRequest(http.MethodPost, "/api/raffles/raffle-samuel-01/orders", bytes.NewBufferString(`{"numbers":[5]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, recebeu %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Error     string `json:"error"`
		MPStatus  int    `json:"mp_status"`
		MPMessage string `json:"mp_message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("erro decodificando resposta: %v", err)
	}
	if !strings.Contains(resp.Error, "13253") || !strings.Contains(strings.ToLower(resp.Error), "chave pix") {
		t.Fatalf("esperava mensagem amigável de chave PIX (13253), recebeu: %s", resp.Error)
	}
	if resp.MPStatus != http.StatusBadRequest || resp.MPMessage == "" {
		t.Fatalf("esperava metadados mp_status e mp_message preenchidos, recebeu: %+v", resp)
	}

	// Confirma que o número 5 foi liberado imediatamente e não ficou travado como pending
	tickets, err := repo.ListRaffleTickets(context.Background(), "raffle-samuel-01")
	if err != nil {
		t.Fatalf("erro listando tickets: %v", err)
	}
	for _, tk := range tickets {
		if tk.Number == 5 && tk.Status == raffle.StatusPending {
			t.Fatalf("esperava número 5 liberado após falha do Mercado Pago, mas ainda está pending")
		}
	}
}
