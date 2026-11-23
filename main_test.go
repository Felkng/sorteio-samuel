package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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
		case r.Method == http.MethodPost && r.URL.Path == "/v1/orders":
			if r.Header.Get("X-Idempotency-Key") == "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"message":"missing X-Idempotency-Key"}`))
				return
			}
			var req mercadopago.CreateOrderRequest
			_ = json.NewDecoder(r.Body).Decode(&req)

			w.WriteHeader(http.StatusCreated)
			resp := mercadopago.OrderResponse{
				ID:                "ORD_TEST_42",
				Type:              "online",
				TotalAmount:       req.TotalAmount,
				ExternalReference: req.ExternalReference,
				Status:            "action_required",
				StatusDetail:      "waiting_transfer",
				Transactions: mercadopago.OrderTransactionsResponse{
					Payments: []mercadopago.OrderPaymentResponse{
						{
							ID:           "PAY_TEST_42",
							Amount:       req.TotalAmount,
							Status:       "action_required",
							StatusDetail: "waiting_transfer",
							PaymentMethod: mercadopago.OrderPaymentMethod{
								ID:           "pix",
								Type:         "bank_transfer",
								QRCode:       "00020126580014br.gov.bcb.pix.orders.42",
								QRCodeBase64: "iVBORw0KGgoAAAANSUhEUg==",
								TicketURL:    "https://www.mercadopago.com.br/payments/ORD_TEST_42/ticket",
							},
						},
					},
				},
			}
			_ = json.NewEncoder(w).Encode(resp)

		case r.Method == http.MethodGet && r.URL.Path == "/v1/orders/ORD_TEST_42":
			w.WriteHeader(http.StatusOK)
			resp := mercadopago.OrderResponse{
				ID:                "ORD_TEST_42",
				Type:              "online",
				TotalAmount:       "15.00",
				ExternalReference: "raffle_number_42",
				Status:            "processed",
				StatusDetail:      "accredited",
			}
			_ = json.NewEncoder(w).Encode(resp)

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
				TransactionAmount: 20.00,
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

func TestPixOrdersAndPaymentsAndWebhookFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockMP := setupMockMPServer(t)
	defer mockMP.Close()

	mpClient := mercadopago.NewClient("APP_USR-TEST-TOKEN", "123456", "https://example.com/api/webhooks/mercadopago")
	mpClient.BaseURL = mockMP.URL

	raffleStore := raffle.NewStore()
	srv := NewServer(mpClient, raffleStore)
	router := srv.SetupRouter()

	// 1. Escolher o número 42 usando a nova Orders API (/api/orders/pix)
	orderReqBody := `{"number": 42, "amount": 15.00, "email": "samuel@exemplo.com"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/orders/pix", bytes.NewBufferString(orderReqBody))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("esperava status 201 no POST /api/orders/pix, recebeu %d: %s", w1.Code, w1.Body.String())
	}

	// Tentar escolher o mesmo número 42 novamente deve retornar 409 Conflict
	reqDuplicate := httptest.NewRequest(http.MethodPost, "/api/orders/pix", bytes.NewBufferString(orderReqBody))
	reqDuplicate.Header.Set("Content-Type", "application/json")
	wDup := httptest.NewRecorder()
	router.ServeHTTP(wDup, reqDuplicate)
	if wDup.Code != http.StatusConflict {
		t.Fatalf("esperava status 409 ao reservar número já pendente, recebeu %d", wDup.Code)
	}

	// 2. Simular o Webhook do Mercado Pago confirmando a Order ORD_TEST_42
	webhookOrderBody := `{"action": "order.processed", "type": "order", "data": {"id": "ORD_TEST_42"}}`
	reqWebhook1 := httptest.NewRequest(http.MethodPost, "/api/webhooks/mercadopago", bytes.NewBufferString(webhookOrderBody))
	reqWebhook1.Header.Set("Content-Type", "application/json")
	wWebhook1 := httptest.NewRecorder()
	router.ServeHTTP(wWebhook1, reqWebhook1)

	if wWebhook1.Code != http.StatusOK {
		t.Fatalf("esperava status 200 no webhook de order, recebeu %d: %s", wWebhook1.Code, wWebhook1.Body.String())
	}

	// 3. Escolher o número 77 usando a Payments API (/api/payments/pix)
	payReqBody := `{"number": 77, "amount": 20.00, "email": "participante@exemplo.com"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/payments/pix", bytes.NewBufferString(payReqBody))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("esperava status 201 no POST /api/payments/pix, recebeu %d: %s", w2.Code, w2.Body.String())
	}

	// 4. Simular o Webhook do Mercado Pago confirmando o Payment 99887766
	webhookPayBody := `{"action": "payment.updated", "type": "payment", "data": {"id": "99887766"}}`
	reqWebhook2 := httptest.NewRequest(http.MethodPost, "/api/webhooks/mercadopago", bytes.NewBufferString(webhookPayBody))
	reqWebhook2.Header.Set("Content-Type", "application/json")
	wWebhook2 := httptest.NewRecorder()
	router.ServeHTTP(wWebhook2, reqWebhook2)

	if wWebhook2.Code != http.StatusOK {
		t.Fatalf("esperava status 200 no webhook de payment, recebeu %d: %s", wWebhook2.Code, wWebhook2.Body.String())
	}

	// 5. Verificar em GET /api/numbers se ambos os números (42 e 77) estão com status "paid"
	reqList := httptest.NewRequest(http.MethodGet, "/api/numbers", nil)
	wList := httptest.NewRecorder()
	router.ServeHTTP(wList, reqList)

	var listResp struct {
		Tickets []raffle.Ticket `json:"tickets"`
	}
	if err := json.Unmarshal(wList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("erro ao decodificar /api/numbers: %v", err)
	}

	if len(listResp.Tickets) != 2 {
		t.Fatalf("esperava 2 números confirmados, encontrou %d", len(listResp.Tickets))
	}
	for _, tk := range listResp.Tickets {
		if tk.Status != raffle.StatusPaid {
			t.Errorf("esperava número %d com status 'paid', mas está '%s'", tk.Number, tk.Status)
		}
	}

	// 6. Testar criação de Loja (POST /api/stores com payload padrão)
	reqStore := httptest.NewRequest(http.MethodPost, "/api/stores", nil)
	wStore := httptest.NewRecorder()
	router.ServeHTTP(wStore, reqStore)
	if wStore.Code != http.StatusCreated {
		t.Fatalf("esperava status 201 no POST /api/stores, recebeu %d: %s", wStore.Code, wStore.Body.String())
	}
}
