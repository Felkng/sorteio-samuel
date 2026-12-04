package mercadopago

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type APIErrorCause struct {
	Code        any    `json:"code,omitempty"`
	Description string `json:"description,omitempty"`
	Data        string `json:"data,omitempty"`
}

type APIErrorResponse struct {
	Message string          `json:"message,omitempty"`
	Error   string          `json:"error,omitempty"`
	Status  int             `json:"status,omitempty"`
	Cause   []APIErrorCause `json:"cause,omitempty"`
}

// ParseAPIError tenta decodificar o payload de erro padrão da API do Mercado Pago.
func ParseAPIError(rawBody []byte) *APIErrorResponse {
	if len(rawBody) == 0 {
		return nil
	}
	var apiErr APIErrorResponse
	if err := json.Unmarshal(rawBody, &apiErr); err != nil {
		return nil
	}
	if apiErr.Message == "" && apiErr.Error == "" && len(apiErr.Cause) == 0 {
		return nil
	}
	return &apiErr
}

func (e *APIErrorResponse) hasCauseCode(code string) bool {
	if e == nil {
		return false
	}
	for _, c := range e.Cause {
		if fmt.Sprintf("%v", c.Code) == code {
			return true
		}
	}
	return false
}

func (e *APIErrorResponse) combinedText() string {
	if e == nil {
		return ""
	}
	parts := []string{e.Message, e.Error}
	for _, c := range e.Cause {
		parts = append(parts, fmt.Sprintf("%v", c.Code), c.Description)
	}
	return strings.ToLower(strings.Join(parts, " "))
}

// FormatAPIErrorMessage traduz os erros mais comuns do Mercado Pago para mensagens claras em PT-BR,
// preservando detalhes técnicos úteis para diagnóstico.
func FormatAPIErrorMessage(status int, rawBody []byte, fallbackErr error) (string, *APIErrorResponse) {
	parsed := ParseAPIError(rawBody)

	if parsed == nil {
		if fallbackErr != nil {
			return fmt.Sprintf("Falha na comunicação com o Mercado Pago: %v", fallbackErr), nil
		}
		return fmt.Sprintf("Erro inesperado no Mercado Pago (HTTP %d).", status), nil
	}

	combined := parsed.combinedText()

	switch {
	case parsed.hasCauseCode("13253") || strings.Contains(combined, "collector user without key enabled for qr"):
		return "Não foi possível gerar o QR Code PIX: a conta recebedora do Mercado Pago não possui uma chave PIX cadastrada/habilitada (código 13253). Cadastre uma chave PIX na conta configurada no MP_ACCESS_TOKEN.", parsed

	case status == http.StatusUnauthorized || strings.Contains(combined, "unauthorized") || strings.Contains(combined, "invalid_token"):
		return "Falha de autenticação com o Mercado Pago (HTTP 401): verifique se o MP_ACCESS_TOKEN configurado no .env é válido e está ativo.", parsed

	case strings.Contains(combined, "notification_url"):
		return fmt.Sprintf("Não foi possível gerar o PIX: o Mercado Pago rejeitou a URL de webhook (MP_WEBHOOK_URL). Detalhe: %s", buildRawDetail(parsed)), parsed

	case strings.Contains(combined, "cannot pay to yourself") || strings.Contains(combined, "payer cannot be the same") || strings.Contains(combined, "same user"):
		return "Não foi possível gerar o PIX: o e-mail do comprador não pode ser o mesmo da conta recebedora do Mercado Pago.", parsed

	case strings.Contains(combined, "payer.email") || strings.Contains(combined, "invalid email"):
		return fmt.Sprintf("Não foi possível gerar o PIX: e-mail do comprador inválido para o Mercado Pago. Detalhe: %s", buildRawDetail(parsed)), parsed
	}

	return fmt.Sprintf("Erro do Mercado Pago (HTTP %d): %s", status, buildRawDetail(parsed)), parsed
}

func buildRawDetail(parsed *APIErrorResponse) string {
	parts := make([]string, 0, 3)
	if parsed.Message != "" {
		parts = append(parts, parsed.Message)
	} else if parsed.Error != "" {
		parts = append(parts, parsed.Error)
	}

	causeParts := make([]string, 0, len(parsed.Cause))
	for _, c := range parsed.Cause {
		codeStr := strings.TrimSpace(fmt.Sprintf("%v", c.Code))
		desc := strings.TrimSpace(c.Description)
		switch {
		case codeStr != "" && codeStr != "<nil>" && desc != "":
			causeParts = append(causeParts, fmt.Sprintf("[%s] %s", codeStr, desc))
		case desc != "":
			causeParts = append(causeParts, desc)
		case codeStr != "" && codeStr != "<nil>":
			causeParts = append(causeParts, fmt.Sprintf("[%s]", codeStr))
		}
	}
	if len(causeParts) > 0 {
		parts = append(parts, strings.Join(causeParts, "; "))
	}

	if len(parts) == 0 {
		return "requisição rejeitada"
	}
	return strings.Join(parts, " — ")
}
