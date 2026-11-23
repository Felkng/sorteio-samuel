package mercadopago

// ============================================================================
// 1. ORDERS API (/v1/orders) — Nova API Recomendada para Checkout Transparente
// ============================================================================

type CreateOrderRequest struct {
	Type              string            `json:"type"`                         // "online"
	TotalAmount       string            `json:"total_amount"`                 // ex: "10.00" (string decimal na Orders API)
	ExternalReference string            `json:"external_reference,omitempty"` // ex: "raffle_number_42"
	Description       string            `json:"description,omitempty"`
	Payer             OrderPayer        `json:"payer"`
	Transactions      OrderTransactions `json:"transactions"`
}

type OrderPayer struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
}

type OrderTransactions struct {
	Payments []OrderPaymentRequest `json:"payments"`
}

type OrderPaymentRequest struct {
	Amount        string             `json:"amount"` // ex: "10.00"
	PaymentMethod OrderPaymentMethod `json:"payment_method"`
}

type OrderPaymentMethod struct {
	ID           string `json:"id"`                       // "pix"
	Type         string `json:"type"`                     // "bank_transfer"
	QRCode       string `json:"qr_code,omitempty"`        // Retornado na resposta
	QRCodeBase64 string `json:"qr_code_base64,omitempty"` // Retornado na resposta
	TicketURL    string `json:"ticket_url,omitempty"`     // Retornado na resposta
}

type OrderResponse struct {
	ID                string                    `json:"id"`
	Type              string                    `json:"type"`
	TotalAmount       string                    `json:"total_amount"`
	ExternalReference string                    `json:"external_reference"`
	Status            string                    `json:"status"`        // "action_required", "processed", "cancelled"
	StatusDetail      string                    `json:"status_detail"` // "waiting_transfer", "accredited"
	Transactions      OrderTransactionsResponse `json:"transactions"`
}

type OrderTransactionsResponse struct {
	Payments []OrderPaymentResponse `json:"payments"`
}

type OrderPaymentResponse struct {
	ID            string             `json:"id"`
	Amount        string             `json:"amount"`
	Status        string             `json:"status"`
	StatusDetail  string             `json:"status_detail"`
	PaymentMethod OrderPaymentMethod `json:"payment_method"`
}

// IsPaid verifica se a Order ou seu pagamento interno já foi confirmado/aprovado.
func (o *OrderResponse) IsPaid() bool {
	if o == nil {
		return false
	}
	if o.Status == "processed" || o.Status == "approved" || o.StatusDetail == "accredited" {
		return true
	}
	for _, p := range o.Transactions.Payments {
		if p.Status == "processed" || p.Status == "approved" || p.StatusDetail == "accredited" {
			return true
		}
	}
	return false
}

// ExtractPIXData extrai o qr_code, qr_code_base64 e ticket_url do primeiro pagamento da Order.
func (o *OrderResponse) ExtractPIXData() (qrCode, qrCodeBase64, ticketURL string) {
	if o == nil || len(o.Transactions.Payments) == 0 {
		return "", "", ""
	}
	pm := o.Transactions.Payments[0].PaymentMethod
	return pm.QRCode, pm.QRCodeBase64, pm.TicketURL
}

// ============================================================================
// 2. PAYMENTS API (/v1/payments) — API Tradicional do Checkout Transparente
// ============================================================================

type CreatePixPaymentRequest struct {
	TransactionAmount float64      `json:"transaction_amount"` // ex: 10.00 (float64 na Payments API)
	Description       string       `json:"description"`
	PaymentMethodID   string       `json:"payment_method_id"` // "pix"
	ExternalReference string       `json:"external_reference,omitempty"`
	NotificationURL   string       `json:"notification_url,omitempty"`
	Payer             PaymentPayer `json:"payer"`
}

type PaymentPayer struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
}

type PixPaymentResponse struct {
	ID                 int64              `json:"id"`
	Status             string             `json:"status"`        // "pending", "approved", "cancelled"
	StatusDetail       string             `json:"status_detail"` // "pending_waiting_transfer", "accredited"
	TransactionAmount  float64            `json:"transaction_amount"`
	Description        string             `json:"description"`
	PaymentMethodID    string             `json:"payment_method_id"`
	ExternalReference  string             `json:"external_reference"`
	PointOfInteraction PointOfInteraction `json:"point_of_interaction"`
}

type PointOfInteraction struct {
	Type            string          `json:"type"`
	TransactionData TransactionData `json:"transaction_data"`
}

type TransactionData struct {
	QRCode       string `json:"qr_code"`
	QRCodeBase64 string `json:"qr_code_base64"`
	TicketURL    string `json:"ticket_url"`
}

func (p *PixPaymentResponse) IsPaid() bool {
	if p == nil {
		return false
	}
	return p.Status == "approved" || p.StatusDetail == "accredited"
}

// ============================================================================
// 3. WEBHOOK NOTIFICATION (Orders & Payments)
// ============================================================================

type WebhookNotification struct {
	Action      string      `json:"action"` // ex: "payment.updated", "order.processed"
	APIVersion  string      `json:"api_version"`
	Type        string      `json:"type"`  // "payment" ou "order"
	Topic       string      `json:"topic"` // fallback para formato antigo
	DateCreated string      `json:"date_created"`
	LiveMode    bool        `json:"live_mode"`
	Data        WebhookData `json:"data"`
}

type WebhookData struct {
	ID string `json:"id"`
}

// ============================================================================
// 4. STORES & POS API (/users/{USER_ID}/stores e /v2/pos)
// ============================================================================

type DayHours struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

type BusinessHours struct {
	Monday    []DayHours `json:"monday,omitempty"`
	Tuesday   []DayHours `json:"tuesday,omitempty"`
	Wednesday []DayHours `json:"wednesday,omitempty"`
	Thursday  []DayHours `json:"thursday,omitempty"`
	Friday    []DayHours `json:"friday,omitempty"`
	Saturday  []DayHours `json:"saturday,omitempty"`
	Sunday    []DayHours `json:"sunday,omitempty"`
}

type StoreLocation struct {
	StreetNumber string  `json:"street_number"`
	StreetName   string  `json:"street_name"`
	CityName     string  `json:"city_name"`
	StateName    string  `json:"state_name"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Reference    string  `json:"reference,omitempty"`
}

type CreateStoreRequest struct {
	Name          string         `json:"name"`
	BusinessHours *BusinessHours `json:"business_hours,omitempty"`
	ExternalID    string         `json:"external_id"`
	Location      StoreLocation  `json:"location"`
}

// DefaultTestStoreRequest retorna o payload padrão de criação de Loja conforme documentação enviada.
func DefaultTestStoreRequest() CreateStoreRequest {
	return CreateStoreRequest{
		Name: "Loja Instore",
		BusinessHours: &BusinessHours{
			Monday: []DayHours{
				{Open: "08:00", Close: "12:00"},
			},
			Tuesday: []DayHours{
				{Open: "09:00", Close: "18:00"},
			},
		},
		ExternalID: "LOJ001",
		Location: StoreLocation{
			StreetNumber: "0123",
			StreetName:   "Nome da rua de exemplo.",
			CityName:     "Nome da cidade.",
			StateName:    "Nome do estado.",
			Latitude:     27.175193925922862,
			Longitude:    78.04213533235064,
			Reference:    "Perto do Mercado Pago.",
		},
	}
}

type CreatePOSRequest struct {
	Name            string     `json:"name,omitempty"`
	StoreID         string     `json:"store_id,omitempty"`
	ExternalStoreID string     `json:"external_store_id,omitempty"`
	ExternalID      string     `json:"external_id,omitempty"`
	Config          *POSConfig `json:"config,omitempty"`
}

type POSConfig struct {
	QR POSQRConfig `json:"qr"`
}

type POSQRConfig struct {
	OperatingMode string `json:"operating_mode,omitempty"` // "pdv" ou "standalone"
	Category      int    `json:"category,omitempty"`
	URL           string `json:"url,omitempty"`
}
