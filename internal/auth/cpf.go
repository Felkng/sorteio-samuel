package auth

import "unicode"

// SanitizeCPF remove qualquer caractere não numérico do CPF.
func SanitizeCPF(raw string) string {
	digits := make([]rune, 0, 11)
	for _, r := range raw {
		if unicode.IsDigit(r) {
			digits = append(digits, r)
		}
	}
	return string(digits)
}

// ValidateCPF valida um CPF brasileiro verificando tamanho, sequência repetida e os 2 dígitos verificadores.
func ValidateCPF(raw string) bool {
	cpf := SanitizeCPF(raw)
	if len(cpf) != 11 {
		return false
	}

	// Rejeita CPFs com todos os dígitos iguais (ex: 00000000000, 11111111111)
	allSame := true
	for i := 1; i < 11; i++ {
		if cpf[i] != cpf[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}

	// 1º dígito verificador
	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(cpf[i]-'0') * (10 - i)
	}
	rem := (sum * 10) % 11
	if rem == 10 {
		rem = 0
	}
	if rem != int(cpf[9]-'0') {
		return false
	}

	// 2º dígito verificador
	sum = 0
	for i := 0; i < 10; i++ {
		sum += int(cpf[i]-'0') * (11 - i)
	}
	rem = (sum * 10) % 11
	if rem == 10 {
		rem = 0
	}
	return rem == int(cpf[10]-'0')
}
