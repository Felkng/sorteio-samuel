package raffle

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	ExternalRefPrefix      = "raffle_number_"
	OrderExternalRefPrefix = "order_"
)

var (
	ErrRaffleNotFound     = errors.New("sorteio não encontrado")
	ErrRaffleNotActive    = errors.New("este sorteio não está ativo para novas reservas")
	ErrInvalidOrderInput  = errors.New("dados do pedido inválidos")
	ErrNumbersUnavailable = errors.New("um ou mais números selecionados não estão disponíveis")
	ErrOrderNotFound      = errors.New("pedido não encontrado")
	ErrNoPaidTickets      = errors.New("não há bilhetes pagos neste sorteio para realizar a apuração")
	ErrRaffleAlreadyDrawn = errors.New("este sorteio já foi apurado")
	ErrTicketNotPaid      = errors.New("o número informado não está pago neste sorteio")
	ErrUserNotFound         = errors.New("usuário não encontrado")
	ErrLastAdminProtected   = errors.New("não é possível remover o perfil de administrador do único admin ativo")
	ErrLandingBlockNotFound = errors.New("bloco da página inicial não encontrado")
)

type NumberStatus string

const (
	StatusAvailable NumberStatus = "available"
	StatusPending   NumberStatus = "pending"
	StatusPaid      NumberStatus = "paid"
	StatusExpired   NumberStatus = "expired"
	StatusCancelled NumberStatus = "cancelled"
)

type Reservation struct {
	ID                string       `json:"id"`
	Number            int          `json:"number"`
	BuyerEmail        string       `json:"buyer_email"`
	BuyerWhatsApp     string       `json:"buyer_whatsapp"`
	Amount            float64      `json:"amount"`
	TransactionID     string       `json:"transaction_id"`
	ExternalReference string       `json:"external_reference"`
	QRCode            string       `json:"qr_code,omitempty"`
	QRCodeBase64      string       `json:"qr_code_base64,omitempty"`
	TicketURL         string       `json:"ticket_url,omitempty"`
	Status            NumberStatus `json:"status"`
	CreatedAt         time.Time    `json:"created_at"`
	ExpiresAt         time.Time    `json:"expires_at"`
	PaidAt            *time.Time   `json:"paid_at,omitempty"`
}

type TicketView struct {
	Number            int          `json:"number"`
	Status            NumberStatus `json:"status"`
	BuyerEmail        string       `json:"buyer_email,omitempty"`
	BuyerWhatsApp     string       `json:"buyer_whatsapp,omitempty"`
	Amount            float64      `json:"amount"`
	TransactionID     string       `json:"transaction_id,omitempty"`
	ExternalReference string       `json:"external_reference,omitempty"`
	QRCode            string       `json:"qr_code,omitempty"`
	QRCodeBase64      string       `json:"qr_code_base64,omitempty"`
	TicketURL         string       `json:"ticket_url,omitempty"`
	ExpiresAt         *time.Time   `json:"expires_at,omitempty"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

type RaffleStatus string

const (
	RaffleStatusDraft  RaffleStatus = "draft"
	RaffleStatusActive RaffleStatus = "active"
	RaffleStatusClosed RaffleStatus = "closed"
	RaffleStatusDrawn  RaffleStatus = "drawn"
)

type RangeMode string

const (
	RangeModeFixed     RangeMode = "fixed"
	RangeModeUnlimited RangeMode = "unlimited"
)

type LandingBlock struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"` // "text" | "image" | "video"
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	DisplayOrder int       `json:"display_order"`
	Active       bool      `json:"active"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Raffle struct {
	ID                  string       `json:"id"`
	Title               string       `json:"title"`
	Description         string       `json:"description"`
	CoverImageURL       string       `json:"cover_image_url"`
	TicketPrice         float64      `json:"ticket_price"`
	RangeMode           RangeMode    `json:"range_mode"`
	RangeStart          int          `json:"range_start"`
	RangeEnd            *int         `json:"range_end,omitempty"`
	LastAllocatedNumber int          `json:"last_allocated_number"`
	Status              RaffleStatus `json:"status"`
	StartsAt            *time.Time   `json:"starts_at,omitempty"`
	EndsAt              *time.Time   `json:"ends_at,omitempty"`
	WinnerNumber        *int         `json:"winner_number,omitempty"`
	DrawMethod          string       `json:"draw_method,omitempty"`
	DrawNotes           string       `json:"draw_notes,omitempty"`
	DrawnAt             *time.Time   `json:"drawn_at,omitempty"`
	MetadataJSON        string       `json:"metadata_json"`
	CreatedAt           time.Time    `json:"created_at"`
}

type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	CPF          string    `json:"cpf"`
	Email        string    `json:"email"`
	WhatsApp     string    `json:"whatsapp"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusExpired   OrderStatus = "expired"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID           string      `json:"id"`
	RaffleID     string      `json:"raffle_id"`
	UserID       string      `json:"user_id"`
	TotalAmount  float64     `json:"total_amount"`
	Quantity     int         `json:"quantity"`
	Origin       string      `json:"origin"`
	MPPaymentID  string      `json:"mp_payment_id,omitempty"`
	QRCode       string      `json:"qr_code,omitempty"`
	QRCodeBase64 string      `json:"qr_code_base64,omitempty"`
	TicketURL    string      `json:"ticket_url,omitempty"`
	Status       OrderStatus `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	ExpiresAt    time.Time   `json:"expires_at"`
	PaidAt       *time.Time  `json:"paid_at,omitempty"`
}

type RaffleTicket struct {
	ID        string       `json:"id"`
	RaffleID  string       `json:"raffle_id"`
	Number    int          `json:"number"`
	OrderID   string       `json:"order_id"`
	UserID    string       `json:"user_id"`
	Status    NumberStatus `json:"status"`
	ExpiresAt *time.Time   `json:"expires_at,omitempty"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type Receipt struct {
	ID             string    `json:"id"`
	TicketID       string    `json:"ticket_id"`
	RaffleID       string    `json:"raffle_id"`
	RaffleTitle    string    `json:"raffle_title,omitempty"`
	OrderID        string    `json:"order_id"`
	UserID         string    `json:"user_id"`
	BuyerName      string    `json:"buyer_name,omitempty"`
	BuyerCPF       string    `json:"buyer_cpf,omitempty"`
	BuyerEmail     string    `json:"buyer_email,omitempty"`
	BuyerWhatsApp  string    `json:"buyer_whatsapp,omitempty"`
	Number         int       `json:"number"`
	AuthHash       string    `json:"auth_hash"`
	WhatsAppStatus string    `json:"whatsapp_status"`
	IssuedAt       time.Time `json:"issued_at"`
}

type OrderDetails struct {
	Order    Order          `json:"order"`
	Tickets  []RaffleTicket `json:"tickets"`
	Receipts []Receipt      `json:"receipts"`
}

type ReceiptValidation struct {
	Valid   bool     `json:"valid"`
	Reason  string   `json:"reason,omitempty"`
	Receipt *Receipt `json:"receipt,omitempty"`
	Raffle  *Raffle  `json:"raffle,omitempty"`
	Buyer   *User    `json:"buyer,omitempty"`
}

type RaffleMetrics struct {
	Raffle          Raffle  `json:"raffle"`
	PaidCount       int     `json:"paid_count"`
	PendingCount    int     `json:"pending_count"`
	OnlineRevenue   float64 `json:"online_revenue"`
	PhysicalRevenue float64 `json:"physical_revenue"`
	TotalRevenue    float64 `json:"total_revenue"`
}

type AdminDashboard struct {
	TotalRevenue        float64         `json:"total_revenue"`
	OnlineRevenue       float64         `json:"online_revenue"`
	PhysicalRevenue     float64         `json:"physical_revenue"`
	TotalTicketsPaid    int             `json:"total_tickets_paid"`
	TotalTicketsPending int             `json:"total_tickets_pending"`
	TotalOrdersPaid     int             `json:"total_orders_paid"`
	TotalUsers          int             `json:"total_users"`
	ActiveRaffles       int             `json:"active_raffles"`
	FinishedRaffles     int             `json:"finished_raffles"`
	Raffles             []RaffleMetrics `json:"raffles"`
}

type ParticipantTicket struct {
	TicketID      string       `json:"ticket_id"`
	Number        int          `json:"number"`
	Status        NumberStatus `json:"status"`
	Origin        string       `json:"origin"`
	OrderID       string       `json:"order_id"`
	UserID        string       `json:"user_id"`
	BuyerName     string       `json:"buyer_name"`
	BuyerCPF      string       `json:"buyer_cpf"`
	BuyerWhatsApp string       `json:"buyer_whatsapp"`
	BuyerEmail    string       `json:"buyer_email"`
	ReceiptHash   string       `json:"receipt_hash,omitempty"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

type PhysicalBuyerInput struct {
	UserID   string `json:"user_id"`
	Name     string `json:"name"`
	CPF      string `json:"cpf"`
	Email    string `json:"email"`
	WhatsApp string `json:"whatsapp"`
}

type DrawResult struct {
	Raffle        *Raffle  `json:"raffle"`
	WinnerNumber  int      `json:"winner_number"`
	WinnerUser    *User    `json:"winner_user,omitempty"`
	WinnerReceipt *Receipt `json:"winner_receipt,omitempty"`
}

type AdminUserUpdateInput struct {
	Name         string
	CPF          string
	Email        string
	WhatsApp     string
	Role         UserRole
	PasswordHash string // opcional: só altera se não vazio
}

// Repository define a interface de persistência do sorteio (compatível com SQLite e PostgreSQL).
type Repository interface {
	// Fase 1 — Landing Page e Catálogo de Sorteios
	ListLandingBlocks(ctx context.Context) ([]LandingBlock, error)
	ListPublicRaffles(ctx context.Context) ([]Raffle, error)
	GetRaffleByID(ctx context.Context, id string) (*Raffle, error)

	// Fase 2 — Usuários, Autenticação e Perfil
	CreateUser(ctx context.Context, user User) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByEmailOrCPF(ctx context.Context, identifier string) (*User, error)
	UpdateUserProfile(ctx context.Context, id, name, email, whatsapp string) (*User, error)
	UpdateUserPassword(ctx context.Context, id, passwordHash string) error
	ListReservationsByEmail(ctx context.Context, email string) ([]Reservation, error)
	CountAdmins(ctx context.Context) (int, error)

	// Fase 3 — Pedidos Multi-Números, Alocação Ilimitada e Comprovantes HMAC-SHA256
	ListRaffleTickets(ctx context.Context, raffleID string) ([]RaffleTicket, error)
	CreateFixedOrderTx(ctx context.Context, raffleID, userID string, numbers []int, ttl time.Duration) (*OrderDetails, error)
	CreateUnlimitedOrderTx(ctx context.Context, raffleID, userID string, quantity int, ttl time.Duration) (*OrderDetails, error)
	SaveOrderPaymentInfo(ctx context.Context, orderID, mpPaymentID, qrCode, qrCodeBase64, ticketURL string) error
	CancelOrder(ctx context.Context, orderID string) error
	ConfirmOrderPayment(ctx context.Context, mpPaymentID, externalRef, hmacSecret string) (*OrderDetails, error)
	GetOrderDetails(ctx context.Context, orderID string) (*OrderDetails, error)
	ListReceiptsByUser(ctx context.Context, userID string) ([]Receipt, error)
	ValidateReceiptByHash(ctx context.Context, authHash, hmacSecret string) (*ReceiptValidation, error)
	ExpireOldOrders(ctx context.Context) (int64, error)

	// Fase 4 — Painel Admin: Dashboard, CRUD Sorteios, Venda Física e Apuração
	GetAdminDashboard(ctx context.Context) (*AdminDashboard, error)
	ListAllRaffles(ctx context.Context) ([]Raffle, error)
	CreateRaffle(ctx context.Context, rf Raffle) (*Raffle, error)
	UpdateRaffle(ctx context.Context, rf Raffle) (*Raffle, error)
	DeleteRaffle(ctx context.Context, raffleID string) error
	ListRaffleParticipants(ctx context.Context, raffleID string) ([]ParticipantTicket, error)
	CreatePhysicalSaleTx(ctx context.Context, raffleID string, buyer PhysicalBuyerInput, numbers []int, quantity int, hmacSecret string) (*OrderDetails, error)
	CloseRaffle(ctx context.Context, raffleID string) (*Raffle, error)
	DrawRaffleWinner(ctx context.Context, raffleID, method string, externalNumber *int, notes string) (*DrawResult, error)
	ListUsers(ctx context.Context, search string) ([]User, error)
	AdminUpdateUser(ctx context.Context, id string, input AdminUserUpdateInput) (*User, error)

	// Fase 5 — CMS da Landing Page (História do Samuel)
	ListAllLandingBlocks(ctx context.Context) ([]LandingBlock, error)
	CreateLandingBlock(ctx context.Context, block LandingBlock) (*LandingBlock, error)
	UpdateLandingBlock(ctx context.Context, block LandingBlock) (*LandingBlock, error)
	DeleteLandingBlock(ctx context.Context, id string) error
	ReorderLandingBlocks(ctx context.Context, orderedIDs []string) error

	// Fase 6 — Automação WhatsApp (Status e Reenvio de Comprovantes)
	UpdateReceiptWhatsAppStatus(ctx context.Context, receiptID, status string) error
	GetReceiptByID(ctx context.Context, receiptID string) (*Receipt, error)
	ListRecentReceipts(ctx context.Context, limit int) ([]Receipt, error)

	// CheckAndReserve tenta reservar um número de forma transacional com TTL.
	CheckAndReserve(ctx context.Context, number int, email, whatsapp string, amount float64, ttl time.Duration) (*Reservation, error)

	// SavePaymentInfo atualiza a reserva com os dados gerados pelo Mercado Pago (QR Code e transaction_id).
	SavePaymentInfo(ctx context.Context, reservationID, transactionID, qrCode, qrCodeBase64, ticketURL string) error

	// CancelReservation cancela uma reserva pendente e libera imediatamente o bilhete.
	CancelReservation(ctx context.Context, reservationID string) error

	// ConfirmPayment confirma o pagamento do bilhete após aprovação do Mercado Pago.
	ConfirmPayment(ctx context.Context, transactionID, externalRef string) (*Reservation, error)

	// ListTickets lista os bilhetes de 1 a 100 com o status atualizado.
	ListTickets(ctx context.Context) ([]TicketView, error)

	// ExpireOldReservations expira reservas pendentes cujo expires_at < time.Now().
	ExpireOldReservations(ctx context.Context) (int64, error)

	// Close fecha a conexão com o banco de dados.
	Close() error
}

func FormatExternalReference(number int) string {
	return fmt.Sprintf("%s%d", ExternalRefPrefix, number)
}

func ParseExternalReference(ref string) (int, bool) {
	if !strings.HasPrefix(ref, ExternalRefPrefix) {
		return 0, false
	}
	numStr := strings.TrimPrefix(ref, ExternalRefPrefix)
	n, err := strconv.Atoi(numStr)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

func FormatOrderExternalReference(orderID string) string {
	return OrderExternalRefPrefix + orderID
}

func ParseOrderExternalReference(ref string) (string, bool) {
	if !strings.HasPrefix(ref, OrderExternalRefPrefix) {
		return "", false
	}
	orderID := strings.TrimSpace(strings.TrimPrefix(ref, OrderExternalRefPrefix))
	if orderID == "" {
		return "", false
	}
	return orderID, true
}
