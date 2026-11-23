package raffle

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const ExternalRefPrefix = "raffle_number_"

type NumberStatus string

const (
	StatusAvailable NumberStatus = "available"
	StatusPending   NumberStatus = "pending"
	StatusPaid      NumberStatus = "paid"
)

type Ticket struct {
	Number            int          `json:"number"`
	Status            NumberStatus `json:"status"`
	BuyerEmail        string       `json:"buyer_email"`
	BuyerWhatsApp     string       `json:"buyer_whatsapp"`
	Amount            float64      `json:"amount"`
	APIType           string       `json:"api_type"` // "payments"
	TransactionID     string       `json:"transaction_id"`
	ExternalReference string       `json:"external_reference"`
	QRCode            string       `json:"qr_code,omitempty"`
	QRCodeBase64      string       `json:"qr_code_base64,omitempty"`
	TicketURL         string       `json:"ticket_url,omitempty"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

type Store struct {
	mu      sync.RWMutex
	tickets map[int]*Ticket
	byTxID  map[string]int
}

func NewStore() *Store {
	return &Store{
		tickets: make(map[int]*Ticket),
		byTxID:  make(map[string]int),
	}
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

// CheckAvailable verifica se um número pode ser escolhido (não está pending nem paid).
func (s *Store) CheckAvailable(number int) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if existing, ok := s.tickets[number]; ok {
		if existing.Status == StatusPaid {
			return fmt.Errorf("o número %d já foi pago por outro participante", number)
		}
		if existing.Status == StatusPending {
			return fmt.Errorf("o número %d já está reservado aguardando pagamento (tx: %s)", number, existing.TransactionID)
		}
	}
	return nil
}

// ReservePending registra o número como pendente com os dados do QR Code PIX gerado.
func (s *Store) ReservePending(t Ticket) (*Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.tickets[t.Number]; ok {
		if existing.Status == StatusPaid {
			return nil, fmt.Errorf("o número %d já foi pago", t.Number)
		}
	}

	t.Status = StatusPending
	t.UpdatedAt = time.Now()
	s.tickets[t.Number] = &t
	if t.TransactionID != "" {
		s.byTxID[t.TransactionID] = t.Number
	}
	copyTicket := t
	return &copyTicket, nil
}

// MarkAsPaid efetiva que o número foi escolhido e pago após confirmação da API do Mercado Pago.
func (s *Store) MarkAsPaid(transactionID, externalReference string) (*Ticket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var targetNumber int
	var found bool

	if num, ok := s.byTxID[transactionID]; ok {
		targetNumber = num
		found = true
	} else if num, ok := ParseExternalReference(externalReference); ok {
		targetNumber = num
		found = true
	}

	if !found {
		return nil, false
	}

	ticket, exists := s.tickets[targetNumber]
	if !exists {
		ticket = &Ticket{
			Number:            targetNumber,
			TransactionID:     transactionID,
			ExternalReference: externalReference,
		}
		s.tickets[targetNumber] = ticket
	}

	ticket.Status = StatusPaid
	if transactionID != "" {
		ticket.TransactionID = transactionID
		s.byTxID[transactionID] = targetNumber
	}
	ticket.UpdatedAt = time.Now()

	copyTicket := *ticket
	return &copyTicket, true
}

// ListAll retorna todos os números reservados/pagos ordenados pelo número.
func (s *Store) ListAll() []Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Ticket, 0, len(s.tickets))
	for _, t := range s.tickets {
		result = append(result, *t)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Number < result[j].Number
	})
	return result
}
