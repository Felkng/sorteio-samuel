package database

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) *SQLiteRepository {
	t.Helper()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_sorteio.db")
	repo, err := NewSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("failed to create sqlite repo: %v", err)
	}
	t.Cleanup(func() {
		_ = repo.Close()
	})
	return repo
}

func TestConcurrentReservationConflict(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	targetNumber := 42
	numWorkers := 10
	ttl := 3 * time.Minute

	var wg sync.WaitGroup
	successCount := 0
	conflictCount := 0
	var mu sync.Mutex

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			email := fmt.Sprintf("user%d@exemplo.com", workerID)
			whatsapp := fmt.Sprintf("1199999000%d", workerID)

			_, err := repo.CheckAndReserve(ctx, targetNumber, email, whatsapp, 1.00, ttl)
			mu.Lock()
			if err == nil {
				successCount++
			} else {
				conflictCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	if successCount != 1 {
		t.Fatalf("esperava exatamente 1 reserva bem-sucedida, obteve %d", successCount)
	}
	if conflictCount != numWorkers-1 {
		t.Fatalf("esperava %d conflitos, obteve %d", numWorkers-1, conflictCount)
	}
}

func TestReservationExpirationTTL(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	targetNumber := 15
	// TTL ultra curto de 50ms para testar expiração
	ttl := 50 * time.Millisecond

	res1, err := repo.CheckAndReserve(ctx, targetNumber, "user1@teste.com", "11999991111", 1.00, ttl)
	if err != nil {
		t.Fatalf("erro ao fazer reserva 1: %v", err)
	}

	// Tentar reservar imediatamente deve falhar (ainda não expirou)
	_, err = repo.CheckAndReserve(ctx, targetNumber, "user2@teste.com", "11999992222", 1.00, ttl)
	if err == nil {
		t.Fatalf("esperava erro de conflito antes da expiração")
	}

	// Aguardar expirar
	time.Sleep(70 * time.Millisecond)

	// Agora um novo usuário deve conseguir reservar com sucesso
	res2, err := repo.CheckAndReserve(ctx, targetNumber, "user2@teste.com", "11999992222", 1.00, ttl)
	if err != nil {
		t.Fatalf("esperava sucesso após a expiração do TTL, obteve erro: %v", err)
	}

	if res2.ID == res1.ID {
		t.Fatalf("esperava uma nova reserva com ID diferente")
	}
}

func TestConfirmPaymentMakesTicketPermanentlyPaid(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	targetNumber := 7
	ttl := 50 * time.Millisecond

	res, err := repo.CheckAndReserve(ctx, targetNumber, "pagador@teste.com", "11988887777", 1.00, ttl)
	if err != nil {
		t.Fatalf("erro na reserva: %v", err)
	}

	txID := "mp_tx_999888"
	err = repo.SavePaymentInfo(ctx, res.ID, txID, "pix_code", "pix_base64", "http://ticket")
	if err != nil {
		t.Fatalf("erro ao salvar payment info: %v", err)
	}

	// Confirmar pagamento
	confirmed, err := repo.ConfirmPayment(ctx, txID, res.ExternalReference)
	if err != nil {
		t.Fatalf("erro ao confirmar pagamento: %v", err)
	}
	if confirmed.Status != "paid" {
		t.Fatalf("esperava status paid, obteve %s", confirmed.Status)
	}

	// Esperar o tempo que antes expiraria a reserva
	time.Sleep(70 * time.Millisecond)

	// Tentar expirar via worker
	_, _ = repo.ExpireOldReservations(ctx)

	// Tentar comprar novamente deve ser estritamente proibido
	_, err = repo.CheckAndReserve(ctx, targetNumber, "outro@teste.com", "11900000000", 1.00, 3*time.Minute)
	if err == nil {
		t.Fatalf("número pago nunca deve poder ser comprado novamente!")
	}
}

func TestMigrationsIdempotency(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	// Verifica se a migration 0001 foi registrada em schema_migrations
	var count int
	err := repo.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM schema_migrations WHERE version = '0001_initial_poc_schema'`).Scan(&count)
	if err != nil {
		t.Fatalf("erro ao consultar schema_migrations: %v", err)
	}
	if count != 1 {
		t.Fatalf("esperava 1 registro para 0001_initial_poc_schema, encontrou %d", count)
	}

	// Rodar RunMigrations novamente deve ser idempotente e não gerar erro
	if err := RunMigrations(ctx, repo.db); err != nil {
		t.Fatalf("erro ao reexecutar RunMigrations: %v", err)
	}

	err = repo.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM schema_migrations WHERE version = '0001_initial_poc_schema'`).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("esperava manter exatamente 1 registro após reexecução, encontrou %d (err=%v)", count, err)
	}
}
