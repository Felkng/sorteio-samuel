package receipts

import (
	"testing"
	"time"
)

func TestComputeAndVerifyAuthHash(t *testing.T) {
	secret := "super-secret-hmac-key"
	issuedAt := time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC)

	hash1 := ComputeAuthHash(secret, "raffle-01", 42, "user-1", "order-1", issuedAt)
	hash2 := ComputeAuthHash(secret, "raffle-01", 42, "user-1", "order-1", issuedAt)

	if len(hash1) != 64 {
		t.Fatalf("esperava hash hex SHA-256 de 64 chars, obteve %d", len(hash1))
	}
	if hash1 != hash2 {
		t.Fatalf("esperava assinatura determinística")
	}

	if !VerifyAuthHash(secret, "raffle-01", 42, "user-1", "order-1", issuedAt, hash1) {
		t.Fatalf("esperava verificação válida para hash original")
	}

	// Alterar qualquer campo deve invalidar a assinatura
	if VerifyAuthHash(secret, "raffle-01", 43, "user-1", "order-1", issuedAt, hash1) {
		t.Fatalf("esperava rejeitar quando número foi adulterado")
	}
	if VerifyAuthHash(secret, "raffle-02", 42, "user-1", "order-1", issuedAt, hash1) {
		t.Fatalf("esperava rejeitar quando sorteio foi adulterado")
	}
	if VerifyAuthHash("wrong-secret", "raffle-01", 42, "user-1", "order-1", issuedAt, hash1) {
		t.Fatalf("esperava rejeitar com chave secreta diferente")
	}
}
