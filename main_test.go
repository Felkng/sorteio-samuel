package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"sorteio_samuel/internal/database"
	"sorteio_samuel/internal/mercadopago"
	"sorteio_samuel/internal/raffle"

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
	if len(rafflesResp.Active) != 1 || len(rafflesResp.Finished) != 1 {
		t.Fatalf("esperava 1 sorteio ativo e 1 encerrado, obteve active=%d finished=%d", len(rafflesResp.Active), len(rafflesResp.Finished))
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
