package auth

import (
	"testing"
	"time"
)

func TestValidateCPF(t *testing.T) {
	validCPFs := []string{
		"52998224725",
		"529.982.247-25",
		"11144477735",
		"111.444.777-35",
	}
	for _, cpf := range validCPFs {
		if !ValidateCPF(cpf) {
			t.Errorf("esperava CPF válido para %q", cpf)
		}
	}

	invalidCPFs := []string{
		"",
		"123",
		"11111111111",
		"00000000000",
		"52998224726",
		"11144477730",
	}
	for _, cpf := range invalidCPFs {
		if ValidateCPF(cpf) {
			t.Errorf("esperava CPF inválido para %q", cpf)
		}
	}
}

func TestPasswordHashAndJWT(t *testing.T) {
	hash, err := HashPassword("minhaSenha123")
	if err != nil {
		t.Fatalf("erro ao gerar hash bcrypt: %v", err)
	}
	if !CheckPassword(hash, "minhaSenha123") {
		t.Fatalf("esperava senha válida")
	}
	if CheckPassword(hash, "outraSenha") {
		t.Fatalf("esperava rejeitar senha incorreta")
	}

	secret := "test-jwt-secret"
	token, err := GenerateToken(secret, "user-123", "user", time.Hour)
	if err != nil {
		t.Fatalf("erro ao gerar JWT: %v", err)
	}

	claims, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("erro ao validar JWT: %v", err)
	}
	if claims.UserID != "user-123" || claims.Role != "user" {
		t.Fatalf("claims inesperadas: %+v", claims)
	}

	if _, err := ParseToken("wrong-secret", token); err == nil {
		t.Fatalf("esperava erro com secret incorreto")
	}

	expiredToken, _ := GenerateToken(secret, "user-123", "user", -time.Minute)
	if _, err := ParseToken(secret, expiredToken); err == nil {
		t.Fatalf("esperava erro para token expirado")
	}
}
