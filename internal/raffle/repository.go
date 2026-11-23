package raffle

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const ExternalRefPrefix = "raffle_number_"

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

// Repository define a interface de persistência do sorteio (compatível com SQLite e PostgreSQL).
type Repository interface {
	// CheckAndReserve tenta reservar um número de forma transacional com TTL.
	CheckAndReserve(ctx context.Context, number int, email, whatsapp string, amount float64, ttl time.Duration) (*Reservation, error)

	// SavePaymentInfo atualiza a reserva com os dados gerados pelo Mercado Pago (QR Code e transaction_id).
	SavePaymentInfo(ctx context.Context, reservationID, transactionID, qrCode, qrCodeBase64, ticketURL string) error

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
