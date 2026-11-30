package receipts

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// ComputeAuthHash gera a assinatura HMAC-SHA256 canônica para um comprovante individual de rifa.
func ComputeAuthHash(secret, raffleID string, number int, userID, orderID string, issuedAt time.Time) string {
	payload := fmt.Sprintf("%s|%d|%s|%s|%d", raffleID, number, userID, orderID, issuedAt.UTC().Unix())
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyAuthHash verifica em tempo constante se o hash informado corresponde à assinatura oficial.
func VerifyAuthHash(secret, raffleID string, number int, userID, orderID string, issuedAt time.Time, providedHash string) bool {
	expected := ComputeAuthHash(secret, raffleID, number, userID, orderID, issuedAt)
	provided := strings.ToLower(strings.TrimSpace(providedHash))
	return hmac.Equal([]byte(expected), []byte(provided))
}
