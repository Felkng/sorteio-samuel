package whatsapp

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"sorteio_samuel/internal/raffle"
)

type StatusInfo struct {
	Status       string    `json:"status"` // "disconnected" | "connecting" | "qr_pending" | "connected"
	Connected    bool      `json:"connected"`
	Phone        string    `json:"phone,omitempty"`
	QRCode       string    `json:"qr_code,omitempty"`
	QRCodeBase64 string    `json:"qr_code_base64,omitempty"`
	LastError    string    `json:"last_error,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Service define a interface de integração WhatsApp (implementada por whatsmeow em produção e mockável em testes).
type Service interface {
	Status() StatusInfo
	Connect(ctx context.Context) error
	Disconnect(ctx context.Context) error
	SendReceipt(ctx context.Context, rc raffle.Receipt) error
	SendText(ctx context.Context, phone, message string) error
	Close()
}

// OnlyDigits remove tudo que não for dígito numérico.
func OnlyDigits(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// NormalizeBRPhone normaliza telefones brasileiros para o padrão DDI+DDD+Número (ex: 5511999998888).
func NormalizeBRPhone(raw string) string {
	digits := strings.TrimLeft(OnlyDigits(raw), "0")
	if digits == "" {
		return ""
	}
	if len(digits) == 10 || len(digits) == 11 {
		return "55" + digits
	}
	return digits
}

// PhoneCandidatesBR retorna o número normalizado e, quando aplicável no Brasil,
// a variante com/sem o 9º dígito para consulta via IsOnWhatsApp.
func PhoneCandidatesBR(raw string) []string {
	norm := NormalizeBRPhone(raw)
	if norm == "" {
		return nil
	}
	candidates := []string{"+" + norm}
	if strings.HasPrefix(norm, "55") {
		if len(norm) == 13 && norm[4] == '9' {
			// Tenta também sem o 9º dígito (contas antigas do WhatsApp BR)
			withoutNine := norm[:4] + norm[5:]
			candidates = append(candidates, "+"+withoutNine)
		} else if len(norm) == 12 {
			// Tenta também com o 9º dígito
			withNine := norm[:4] + "9" + norm[4:]
			candidates = append(candidates, "+"+withNine)
		}
	}
	return candidates
}

var brasiliaLoc = loadBrasiliaLocation()

func loadBrasiliaLocation() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return time.FixedZone("BRT", -3*3600)
	}
	return loc
}

// FormatBrasiliaDateTime formata um timestamp no Horário de Brasília (UTC-3),
// independentemente do fuso horário do servidor ou container.
func FormatBrasiliaDateTime(t time.Time) string {
	return t.In(brasiliaLoc).Format("02/01/2006 às 15:04")
}

// BuildReceiptCaption monta a mensagem amigável do comprovante oficial enviada no WhatsApp.
func BuildReceiptCaption(rc raffle.Receipt) string {
	title := strings.TrimSpace(rc.RaffleTitle)
	if title == "" {
		title = "Sorteio Solidário do Samuel"
	}
	buyer := strings.TrimSpace(rc.BuyerName)
	issued := FormatBrasiliaDateTime(rc.IssuedAt)

	var sb strings.Builder
	sb.WriteString("🎟️ *Comprovante Oficial — ")
	sb.WriteString(title)
	sb.WriteString("*\n\n")
	if buyer != "" {
		sb.WriteString(fmt.Sprintf("👤 *Participante:* %s\n", buyer))
	}
	sb.WriteString(fmt.Sprintf("🍀 *Número da sorte:* #%d\n", rc.Number))
	sb.WriteString(fmt.Sprintf("📅 *Confirmado em:* %s\n", issued))
	sb.WriteString(fmt.Sprintf("🔐 *Código de autenticidade:*\n`%s`\n\n", rc.AuthHash))
	sb.WriteString("Guarde este comprovante e o QR Code acima. Boa sorte! 💚")
	return sb.String()
}
