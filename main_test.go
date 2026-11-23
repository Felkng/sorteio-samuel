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

	srv := NewServer(mpClient, repo)
	router := srv.SetupRouter()

	// 1. Escolher o número 77 com E-mail e WhatsApp usando POST /api/payments/pix
	payReqBody := `{"number": 77, "email": "participante@exemplo.com", "whatsapp": "11999998888"}`
	req := httptest.NewRequest(http.MethodPost, "/api/payments/pix", bytes.NewBufferString(payReqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("esperava status 201 no POST /api/payments/pix, recebeu %d: %s", w.Code, w.Body.String())
	}

	// Tentar escolher o mesmo número 77 novamente deve retornar 409 Conflict
	reqDuplicate := httptest.NewRequest(http.MethodPost, "/api/payments/pix", bytes.NewBufferString(payReqBody))
	reqDuplicate.Header.Set("Content-Type", "application/json")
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

	// 3. Verificar em GET /api/numbers se o número 77 está com status "paid"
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
