package database

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"sorteio_samuel/internal/raffle"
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

func TestLandingBlocksAndRafflesCatalog(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	// 1. Verificar seed da Landing Page (blocos ativos ordenados)
	blocks, err := repo.ListLandingBlocks(ctx)
	if err != nil {
		t.Fatalf("erro ao listar blocos da landing page: %v", err)
	}
	if len(blocks) < 3 {
		t.Fatalf("esperava ao menos 3 blocos de seed (text, image, video), obteve %d", len(blocks))
	}
	for i := 1; i < len(blocks); i++ {
		if blocks[i].DisplayOrder < blocks[i-1].DisplayOrder {
			t.Fatalf("blocos fora de ordem de exibição: %+v", blocks)
		}
	}

	// 2. Inserir um sorteio rascunho e garantir que ListPublicRaffles o oculte
	_, err = repo.db.ExecContext(ctx, `
		INSERT INTO raffles (id, title, status, created_at)
		VALUES ('raffle-draft-test', 'Rascunho Secreto', 'draft', '2026-11-27T00:00:00Z')
	`)
	if err != nil {
		t.Fatalf("erro ao inserir sorteio draft: %v", err)
	}

	raffles, err := repo.ListPublicRaffles(ctx)
	if err != nil {
		t.Fatalf("erro ao listar sorteios públicos: %v", err)
	}
	if len(raffles) < 2 {
		t.Fatalf("esperava ao menos 2 sorteios públicos do seed (ativo + encerrado), obteve %d", len(raffles))
	}
	for _, rf := range raffles {
		if rf.Status == "draft" {
			t.Fatalf("sorteio draft não deveria aparecer na listagem pública: %+v", rf)
		}
	}

	// 3. Buscar sorteio por ID
	rf, err := repo.GetRaffleByID(ctx, "raffle-samuel-01")
	if err != nil || rf == nil {
		t.Fatalf("esperava encontrar raffle-samuel-01, obteve rf=%v err=%v", rf, err)
	}
	if rf.Status != "active" {
		t.Fatalf("esperava status active para raffle-samuel-01, obteve %s", rf.Status)
	}
}

func TestUsersCRUDAndUniqueness(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	u, err := repo.CreateUser(ctx, raffle.User{
		Name:         "Maria Silva",
		CPF:          "529.982.247-25",
		Email:        "Maria@Exemplo.com",
		WhatsApp:     "11999998888",
		PasswordHash: "hashed",
	})
	if err != nil {
		t.Fatalf("erro ao criar usuário: %v", err)
	}
	if u.CPF != "52998224725" || u.Email != "maria@exemplo.com" {
		t.Fatalf("esperava CPF sanitizado e e-mail normalizado, obteve: %+v", u)
	}

	// Duplicidade de CPF deve falhar
	if _, err := repo.CreateUser(ctx, raffle.User{
		Name:         "Outro",
		CPF:          "52998224725",
		Email:        "outro@exemplo.com",
		WhatsApp:     "11999997777",
		PasswordHash: "hashed",
	}); err == nil {
		t.Fatalf("esperava erro de unicidade para CPF duplicado")
	}

	// Busca por e-mail ou CPF formatado
	byEmail, err := repo.GetUserByEmailOrCPF(ctx, "MARIA@EXEMPLO.COM")
	if err != nil || byEmail == nil || byEmail.ID != u.ID {
		t.Fatalf("falha ao buscar por e-mail: %+v err=%v", byEmail, err)
	}
	byCPF, err := repo.GetUserByEmailOrCPF(ctx, "529.982.247-25")
	if err != nil || byCPF == nil || byCPF.ID != u.ID {
		t.Fatalf("falha ao buscar por CPF: %+v err=%v", byCPF, err)
	}

	// Atualização de perfil
	updated, err := repo.UpdateUserProfile(ctx, u.ID, "Maria Souza", "maria.souza@exemplo.com", "11988887777")
	if err != nil || updated.Name != "Maria Souza" || updated.Email != "maria.souza@exemplo.com" {
		t.Fatalf("falha ao atualizar perfil: %+v err=%v", updated, err)
	}
}
