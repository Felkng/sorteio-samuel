package whatsapp

import (
	"strings"
	"testing"
	"time"

	"sorteio_samuel/internal/raffle"
)

func TestNormalizeBRPhoneAndCandidates(t *testing.T) {
	if got := NormalizeBRPhone("(11) 99999-8888"); got != "5511999998888" {
		t.Fatalf("esperava 5511999998888, obteve %s", got)
	}
	if got := NormalizeBRPhone("+55 (38) 98804-1971"); got != "5538988041971" {
		t.Fatalf("esperava 5538988041971, obteve %s", got)
	}

	cands := PhoneCandidatesBR("(11) 99999-8888")
	if len(cands) != 2 || cands[0] != "+5511999998888" || cands[1] != "+551199998888" {
		t.Fatalf("candidatos inesperados: %v", cands)
	}
}

func TestBuildReceiptCaption(t *testing.T) {
	caption := BuildReceiptCaption(raffle.Receipt{
		RaffleTitle: "1º Sorteio Solidário",
		BuyerName:   "Maria Silva",
		Number:      42,
		AuthHash:    "abcdef123456",
		IssuedAt:    time.Date(2026, 12, 4, 19, 30, 0, 0, time.UTC),
	})
	for _, want := range []string{"1º Sorteio Solidário", "Maria Silva", "#42", "abcdef123456", "04/12/2026 às 16:30"} {
		if !strings.Contains(caption, want) {
			t.Fatalf("legenda deveria conter %q, obteve:\n%s", want, caption)
		}
	}

	// Virada de dia em UTC deve recuar para o dia anterior no Horário de Brasília (UTC-3)
	rollover := FormatBrasiliaDateTime(time.Date(2026, 12, 5, 1, 15, 0, 0, time.UTC))
	if rollover != "04/12/2026 às 22:15" {
		t.Fatalf("esperava 04/12/2026 às 22:15, obteve %s", rollover)
	}
}
