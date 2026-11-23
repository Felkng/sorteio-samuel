package mercadopago

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const DefaultBaseURL = "https://api.mercadopago.com"

type Client struct {
	BaseURL     string
	AccessToken string
	UserID      string
	WebhookURL  string
	HTTPClient  *http.Client
}

func NewClient(accessToken, userID, webhookURL string) *Client {
	return &Client{
		BaseURL:     DefaultBaseURL,
		AccessToken: accessToken,
		UserID:      userID,
		WebhookURL:  webhookURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *Client) doRequest(ctx context.Context, method, path string, payload any, withIdempotency bool) ([]byte, int, error) {
	var bodyReader io.Reader
	if payload != nil {
		jsonBytes, err := json.Marshal(payload)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to marshal request payload: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBytes)
	}

	url := fmt.Sprintf("%s%s", c.BaseURL, path)
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	if withIdempotency {
		req.Header.Set("X-Idempotency-Key", uuid.NewString())
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request to Mercado Pago failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

// CreatePixOrder cria uma cobrança PIX dinâmica via nova Orders API (POST /v1/orders).
func (c *Client) CreatePixOrder(ctx context.Context, amount float64, email, externalRef, description string) (*OrderResponse, []byte, int, error) {
	amountStr := fmt.Sprintf("%.2f", amount)
	reqPayload := CreateOrderRequest{
		Type:              "online",
		TotalAmount:       amountStr,
		ExternalReference: externalRef,
		Description:       description,
		Payer: OrderPayer{
			Email: email,
		},
		Transactions: OrderTransactions{
			Payments: []OrderPaymentRequest{
				{
					Amount: amountStr,
					PaymentMethod: OrderPaymentMethod{
						ID:   "pix",
						Type: "bank_transfer",
					},
				},
			},
		},
	}

	rawBody, status, err := c.doRequest(ctx, http.MethodPost, "/v1/orders", reqPayload, true)
	if err != nil {
		return nil, nil, status, err
	}

	if status < 200 || status >= 300 {
		return nil, rawBody, status, fmt.Errorf("mercado pago returned status %d", status)
	}

	var orderResp OrderResponse
	if err := json.Unmarshal(rawBody, &orderResp); err != nil {
		return nil, rawBody, status, fmt.Errorf("failed to decode OrderResponse: %w", err)
	}

	return &orderResp, rawBody, status, nil
}

// GetOrder consulta uma Order pelo seu ID (GET /v1/orders/{id}).
func (c *Client) GetOrder(ctx context.Context, orderID string) (*OrderResponse, []byte, int, error) {
	path := fmt.Sprintf("/v1/orders/%s", orderID)
	rawBody, status, err := c.doRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, nil, status, err
	}

	if status < 200 || status >= 300 {
		return nil, rawBody, status, fmt.Errorf("mercado pago returned status %d", status)
	}

	var orderResp OrderResponse
	if err := json.Unmarshal(rawBody, &orderResp); err != nil {
		return nil, rawBody, status, fmt.Errorf("failed to decode OrderResponse: %w", err)
	}

	return &orderResp, rawBody, status, nil
}

// CreatePixPayment cria uma cobrança PIX dinâmica via Payments API (POST /v1/payments).
func (c *Client) CreatePixPayment(ctx context.Context, amount float64, email, externalRef, description string) (*PixPaymentResponse, []byte, int, error) {
	reqPayload := CreatePixPaymentRequest{
		TransactionAmount: amount,
		Description:       description,
		PaymentMethodID:   "pix",
		ExternalReference: externalRef,
		NotificationURL:   c.WebhookURL,
		Payer: PaymentPayer{
			Email: email,
		},
	}

	rawBody, status, err := c.doRequest(ctx, http.MethodPost, "/v1/payments", reqPayload, true)
	if err != nil {
		return nil, nil, status, err
	}

	if status < 200 || status >= 300 {
		return nil, rawBody, status, fmt.Errorf("mercado pago returned status %d", status)
	}

	var payResp PixPaymentResponse
	if err := json.Unmarshal(rawBody, &payResp); err != nil {
		return nil, rawBody, status, fmt.Errorf("failed to decode PixPaymentResponse: %w", err)
	}

	return &payResp, rawBody, status, nil
}

// GetPayment consulta um pagamento pelo seu ID (GET /v1/payments/{id}).
func (c *Client) GetPayment(ctx context.Context, paymentID string) (*PixPaymentResponse, []byte, int, error) {
	path := fmt.Sprintf("/v1/payments/%s", paymentID)
	rawBody, status, err := c.doRequest(ctx, http.MethodGet, path, nil, false)
	if err != nil {
		return nil, nil, status, err
	}

	if status < 200 || status >= 300 {
		return nil, rawBody, status, fmt.Errorf("mercado pago returned status %d", status)
	}

	var payResp PixPaymentResponse
	if err := json.Unmarshal(rawBody, &payResp); err != nil {
		return nil, rawBody, status, fmt.Errorf("failed to decode PixPaymentResponse: %w", err)
	}

	return &payResp, rawBody, status, nil
}

// CreateStore cria uma loja no Mercado Pago (POST /users/{USER_ID}/stores).
func (c *Client) CreateStore(ctx context.Context, req CreateStoreRequest) ([]byte, int, error) {
	if c.UserID == "" {
		return nil, http.StatusBadRequest, fmt.Errorf("MP_USER_ID is not configured in .env")
	}
	path := fmt.Sprintf("/users/%s/stores", c.UserID)
	return c.doRequest(ctx, http.MethodPost, path, req, false)
}

// CreatePOS cria um caixa vinculado a uma loja no Mercado Pago (POST /v2/pos).
func (c *Client) CreatePOS(ctx context.Context, req CreatePOSRequest) ([]byte, int, error) {
	return c.doRequest(ctx, http.MethodPost, "/v2/pos", req, true)
}
