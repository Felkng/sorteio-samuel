package mercadopago

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestFormatAPIErrorMessage_CollectorWithoutPixKey(t *testing.T) {
	raw := []byte(`{"cause":[{"code":13253,"description":"Error in Financial Identity Use Case"}],"error":"bad_request","message":"Collector user without key enabled for QR rendernull","status":400}`)
	msg, parsed := FormatAPIErrorMessage(http.StatusBadRequest, raw, errors.New("mercado pago returned status 400"))

	if parsed == nil {
		t.Fatalf("expected parsed error response, got nil")
	}
	if !strings.Contains(msg, "13253") || !strings.Contains(strings.ToLower(msg), "chave pix") {
		t.Fatalf("expected friendly PIX key message mentioning 13253, got: %s", msg)
	}
}

func TestFormatAPIErrorMessage_InvalidWebhookURL(t *testing.T) {
	raw := []byte(`{"error":"bad_request","message":"Invalid notification_url","status":400,"cause":[{"code":4004,"description":"notification_url attribute must be valid url"}]}`)
	msg, parsed := FormatAPIErrorMessage(http.StatusBadRequest, raw, errors.New("mercado pago returned status 400"))

	if parsed == nil {
		t.Fatalf("expected parsed error response, got nil")
	}
	if !strings.Contains(msg, "MP_WEBHOOK_URL") {
		t.Fatalf("expected friendly webhook message, got: %s", msg)
	}
}

func TestFormatAPIErrorMessage_GenericMercadoPagoError(t *testing.T) {
	raw := []byte(`{"error":"bad_request","message":"Some custom MP failure","status":400,"cause":[{"code":9999,"description":"detailed cause"}]}`)
	msg, parsed := FormatAPIErrorMessage(http.StatusBadRequest, raw, errors.New("mercado pago returned status 400"))

	if parsed == nil {
		t.Fatalf("expected parsed error response, got nil")
	}
	if !strings.Contains(msg, "Some custom MP failure") || !strings.Contains(msg, "detailed cause") {
		t.Fatalf("expected message and cause in formatted error, got: %s", msg)
	}
}
