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

func TestFixedOrderAtomicRollbackAndExpiration(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	u, err := repo.CreateUser(ctx, raffle.User{
		Name: "Comprador 1", CPF: "52998224725", Email: "c1@teste.com", WhatsApp: "11999990001", PasswordHash: "h",
	})
	if err != nil {
		t.Fatalf("erro ao criar usuário: %v", err)
	}

	// Reservar múltiplos números [5, 10, 15]
	details, err := repo.CreateFixedOrderTx(ctx, "raffle-samuel-01", u.ID, []int{15, 5, 10, 10}, 3*time.Minute)
	if err != nil {
		t.Fatalf("erro ao criar pedido fixo: %v", err)
	}
	if details.Order.Quantity != 3 || details.Order.TotalAmount != 3.00 {
		t.Fatalf("esperava quantity=3 total=3.00, obteve qty=%d total=%.2f", details.Order.Quantity, details.Order.TotalAmount)
	}

	// Tentar reservar [10, 20] deve falhar com rollback atômico (20 NÃO deve ficar preso!)
	_, err = repo.CreateFixedOrderTx(ctx, "raffle-samuel-01", u.ID, []int{10, 20}, 3*time.Minute)
	if err == nil {
		t.Fatalf("esperava conflito pois número 10 já está reservado")
	}

	// Número 20 deve continuar disponível
	details2, err := repo.CreateFixedOrderTx(ctx, "raffle-samuel-01", u.ID, []int{20}, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("número 20 deveria estar livre após rollback atômico: %v", err)
	}
	if details2.Order.Quantity != 1 {
		t.Fatalf("esperava quantity=1")
	}

	// Aguardar expiração e rodar worker ExpireOldOrders
	time.Sleep(1100 * time.Millisecond)
	expiredCount, err := repo.ExpireOldOrders(ctx)
	if err != nil || expiredCount != 1 {
		t.Fatalf("esperava expirar 1 pedido, obteve count=%d err=%v", expiredCount, err)
	}

	// Número 20 deve poder ser reservado novamente
	if _, err := repo.CreateFixedOrderTx(ctx, "raffle-samuel-01", u.ID, []int{20}, 3*time.Minute); err != nil {
		t.Fatalf("número 20 deveria estar livre após expiração: %v", err)
	}
}

func TestUnlimitedOrderConcurrentAllocationNoDuplicates(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	u, err := repo.CreateUser(ctx, raffle.User{
		Name: "Comprador Ilimitado", CPF: "52998224725", Email: "unlim@teste.com", WhatsApp: "11999990002", PasswordHash: "h",
	})
	if err != nil {
		t.Fatalf("erro ao criar usuário: %v", err)
	}

	const workers = 10
	const qtyPerWorker = 3
	var wg sync.WaitGroup
	var mu sync.Mutex
	allocated := make(map[int]bool)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := repo.CreateUnlimitedOrderTx(ctx, "raffle-samuel-02", u.ID, qtyPerWorker, 3*time.Minute)
			if err != nil {
				t.Errorf("erro na alocação ilimitada concorrente: %v", err)
				return
			}
			mu.Lock()
			for _, tk := range d.Tickets {
				if allocated[tk.Number] {
					t.Errorf("número duplicado alocado: %d", tk.Number)
				}
				allocated[tk.Number] = true
			}
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(allocated) != workers*qtyPerWorker {
		t.Fatalf("esperava %d números exclusivos alocados, obteve %d", workers*qtyPerWorker, len(allocated))
	}
}

func TestConfirmOrderPaymentGeneratesReceiptsAndValidatesHMAC(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()
	hmacSecret := "test-hmac-secret"

	u, err := repo.CreateUser(ctx, raffle.User{
		Name: "Pagador Multi", CPF: "52998224725", Email: "multi@teste.com", WhatsApp: "11999990003", PasswordHash: "h",
	})
	if err != nil {
		t.Fatalf("erro ao criar usuário: %v", err)
	}

	created, err := repo.CreateFixedOrderTx(ctx, "raffle-samuel-01", u.ID, []int{1, 2, 3}, 3*time.Minute)
	if err != nil {
		t.Fatalf("erro ao criar pedido: %v", err)
	}

	extRef := raffle.FormatOrderExternalReference(created.Order.ID)
	confirmed, err := repo.ConfirmOrderPayment(ctx, "mp-order-123", extRef, hmacSecret)
	if err != nil {
		t.Fatalf("erro ao confirmar pedido: %v", err)
	}
	if confirmed.Order.Status != raffle.OrderStatusPaid || len(confirmed.Receipts) != 3 {
		t.Fatalf("esperava status paid e 3 comprovantes, obteve status=%s receipts=%d", confirmed.Order.Status, len(confirmed.Receipts))
	}

	// Idempotência: chamar ConfirmOrderPayment novamente não deve duplicar comprovantes
	confirmedAgain, err := repo.ConfirmOrderPayment(ctx, "mp-order-123", extRef, hmacSecret)
	if err != nil || len(confirmedAgain.Receipts) != 3 {
		t.Fatalf("esperava idempotência com 3 comprovantes, obteve %d err=%v", len(confirmedAgain.Receipts), err)
	}

	// Validar primeiro comprovante com segredo correto -> válido
	val, err := repo.ValidateReceiptByHash(ctx, confirmed.Receipts[0].AuthHash, hmacSecret)
	if err != nil || !val.Valid || val.Buyer == nil || val.Raffle == nil {
		t.Fatalf("esperava comprovante válido, obteve: %+v err=%v", val, err)
	}

	// Validar com segredo diferente -> inválido (adulteração)
	valWrongSecret, err := repo.ValidateReceiptByHash(ctx, confirmed.Receipts[0].AuthHash, "outro-segredo")
	if err != nil || valWrongSecret.Valid {
		t.Fatalf("esperava comprovante inválido com segredo divergente: %+v", valWrongSecret)
	}

	// Validar hash inexistente -> inválido
	valMissing, err := repo.ValidateReceiptByHash(ctx, "00000000000000000000000000000000", hmacSecret)
	if err != nil || valMissing.Valid {
		t.Fatalf("esperava comprovante inexistente como inválido: %+v", valMissing)
	}
}

func TestPhase4AdminRaffleCRUDPhysicalSaleDashboardAndDraw(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()
	hmacSecret := "phase4-hmac"

	// 1. Criar sorteio fixo novo
	endNum := 50
	created, err := repo.CreateRaffle(ctx, raffle.Raffle{
		Title:       "Sorteio Especial Fase 4",
		Description: "Teste completo",
		TicketPrice: 2.50,
		RangeMode:   raffle.RangeModeFixed,
		RangeStart:  1,
		RangeEnd:    &endNum,
		Status:      raffle.RaffleStatusActive,
	})
	if err != nil {
		t.Fatalf("erro ao criar sorteio: %v", err)
	}

	// 2. Atualizar título do sorteio
	updated, err := repo.UpdateRaffle(ctx, raffle.Raffle{
		ID:          created.ID,
		Title:       "Sorteio Especial Atualizado",
		Description: "Desc",
		TicketPrice: 2.50,
		Status:      raffle.RaffleStatusActive,
	})
	if err != nil || updated.Title != "Sorteio Especial Atualizado" {
		t.Fatalf("falha ao atualizar sorteio: %+v err=%v", updated, err)
	}

	// 3. Registrar venda física para novo comprador (cria usuário + emite 2 comprovantes HMAC)
	sale, err := repo.CreatePhysicalSaleTx(ctx, created.ID, raffle.PhysicalBuyerInput{
		Name:     "João Presencial",
		CPF:      "529.982.247-25",
		Email:    "joao.fisico@exemplo.com",
		WhatsApp: "(11) 98888-7777",
	}, []int{4, 9}, 0, hmacSecret)
	if err != nil {
		t.Fatalf("erro na venda física: %v", err)
	}
	if sale.Order.Origin != "physical_manual" || sale.Order.TotalAmount != 5.00 || len(sale.Receipts) != 2 {
		t.Fatalf("venda física inesperada: %+v", sale)
	}

	// Validar que o comprovante emitido pela venda física passa na verificação HMAC
	val, err := repo.ValidateReceiptByHash(ctx, sale.Receipts[0].AuthHash, hmacSecret)
	if err != nil || !val.Valid {
		t.Fatalf("comprovante de venda física deveria ser válido: %+v err=%v", val, err)
	}

	// Conflito ao tentar vender número 4 novamente
	if _, err := repo.CreatePhysicalSaleTx(ctx, created.ID, raffle.PhysicalBuyerInput{
		UserID: sale.Order.UserID,
	}, []int{4, 10}, 0, hmacSecret); err == nil {
		t.Fatalf("esperava conflito ao vender número já pago")
	}

	// 4. Dashboard deve refletir receita física de R$ 5,00 e 2 bilhetes pagos
	dash, err := repo.GetAdminDashboard(ctx)
	if err != nil {
		t.Fatalf("erro ao obter dashboard: %v", err)
	}
	if dash.PhysicalRevenue != 5.00 || dash.TotalTicketsPaid != 2 {
		t.Fatalf("métricas do dashboard incorretas: physical=%.2f paid=%d", dash.PhysicalRevenue, dash.TotalTicketsPaid)
	}

	// 5. Encerrar sorteio
	closed, err := repo.CloseRaffle(ctx, created.ID)
	if err != nil || closed.Status != raffle.RaffleStatusClosed {
		t.Fatalf("esperava status closed, obteve %+v err=%v", closed, err)
	}

	// 6. Apuração externa com número não pago (#30) deve falhar
	unpaidNum := 30
	if _, err := repo.DrawRaffleWinner(ctx, created.ID, "physical_external", &unpaidNum, "Teste"); err == nil {
		t.Fatalf("esperava erro ao apurar número não pago")
	}

	// 7. Apuração pelo sistema (crypto/rand) deve escolher entre #4 ou #9
	drawRes, err := repo.DrawRaffleWinner(ctx, created.ID, "system_random", nil, "Sorteio auditado")
	if err != nil {
		t.Fatalf("erro na apuração system_random: %v", err)
	}
	if drawRes.WinnerNumber != 4 && drawRes.WinnerNumber != 9 {
		t.Fatalf("vencedor deveria ser 4 ou 9, obteve %d", drawRes.WinnerNumber)
	}
	if drawRes.WinnerUser == nil || drawRes.WinnerReceipt == nil || drawRes.Raffle.Status != raffle.RaffleStatusDrawn {
		t.Fatalf("resultado da apuração incompleto: %+v", drawRes)
	}
}

func TestAdminUpdateUserIncludingCPFAndLastAdminGuard(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	admin, err := repo.CreateUser(ctx, raffle.User{
		Name: "Admin Unico", CPF: "11144477735", Email: "admin@teste.com", WhatsApp: "11999990000", PasswordHash: "h1", Role: raffle.UserRoleAdmin,
	})
	if err != nil {
		t.Fatalf("erro ao criar admin: %v", err)
	}
	user, err := repo.CreateUser(ctx, raffle.User{
		Name: "Participante", CPF: "52998224725", Email: "part@teste.com", WhatsApp: "11988881111", PasswordHash: "h2", Role: raffle.UserRoleUser,
	})
	if err != nil {
		t.Fatalf("erro ao criar participante: %v", err)
	}

	// Rebaixar o único admin deve ser bloqueado
	if _, err := repo.AdminUpdateUser(ctx, admin.ID, raffle.AdminUserUpdateInput{
		Name: admin.Name, CPF: admin.CPF, Email: admin.Email, WhatsApp: admin.WhatsApp, Role: raffle.UserRoleUser,
	}); err == nil {
		t.Fatalf("esperava erro ao rebaixar o único admin ativo")
	}

	// Alterar CPF do participante para CPF já usado pelo admin deve falhar (conflito)
	if _, err := repo.AdminUpdateUser(ctx, user.ID, raffle.AdminUserUpdateInput{
		Name: user.Name, CPF: "111.444.777-35", Email: user.Email, WhatsApp: user.WhatsApp, Role: raffle.UserRoleUser,
	}); err == nil {
		t.Fatalf("esperava conflito para CPF duplicado")
	}

	// Alterar CPF, nome, email e role do participante com sucesso
	updated, err := repo.AdminUpdateUser(ctx, user.ID, raffle.AdminUserUpdateInput{
		Name:         "Participante Editado",
		CPF:          "153.509.460-56",
		Email:        "part.editado@teste.com",
		WhatsApp:     "(11) 97777-6666",
		Role:         raffle.UserRoleAdmin,
		PasswordHash: "new-hash",
	})
	if err != nil {
		t.Fatalf("erro ao atualizar usuário como admin: %v", err)
	}
	if updated.CPF != "15350946056" || updated.Name != "Participante Editado" || updated.Role != raffle.UserRoleAdmin || updated.PasswordHash != "new-hash" {
		t.Fatalf("usuário atualizado inesperadamente: %+v", updated)
	}
}

func TestPhase5LandingBlocksCMSCRUDAndReorder(t *testing.T) {
	repo := setupTestDB(t)
	ctx := context.Background()

	b1, err := repo.CreateLandingBlock(ctx, raffle.LandingBlock{
		Type: "text", Title: "Capítulo Novo", Content: "Texto da história", Active: true,
	})
	if err != nil || b1.ID == "" {
		t.Fatalf("erro ao criar bloco: %v", err)
	}

	// Ocultar bloco -> não aparece em ListLandingBlocks (público), mas aparece em ListAllLandingBlocks (admin)
	updated, err := repo.UpdateLandingBlock(ctx, raffle.LandingBlock{
		ID: b1.ID, Type: "text", Title: "Capítulo Editado", Content: "Novo texto", Active: false,
	})
	if err != nil || updated.Active || updated.Title != "Capítulo Editado" {
		t.Fatalf("erro ao atualizar bloco: %+v err=%v", updated, err)
	}

	pubBlocks, _ := repo.ListLandingBlocks(ctx)
	for _, pb := range pubBlocks {
		if pb.ID == b1.ID {
			t.Fatalf("bloco oculto não deveria aparecer em ListLandingBlocks")
		}
	}

	allBlocks, _ := repo.ListAllLandingBlocks(ctx)
	if len(allBlocks) < 2 {
		t.Fatalf("esperava ao menos 2 blocos em ListAllLandingBlocks")
	}

	// Reordenar colocando b1 em primeiro
	order := []string{b1.ID}
	for _, blk := range allBlocks {
		if blk.ID != b1.ID {
			order = append(order, blk.ID)
		}
	}
	if err := repo.ReorderLandingBlocks(ctx, order); err != nil {
		t.Fatalf("erro ao reordenar blocos: %v", err)
	}

	reordered, _ := repo.ListAllLandingBlocks(ctx)
	if reordered[0].ID != b1.ID || reordered[0].DisplayOrder != 1 {
		t.Fatalf("esperava %s na posição 1, obteve %+v", b1.ID, reordered[0])
	}

	// Excluir bloco
	if err := repo.DeleteLandingBlock(ctx, b1.ID); err != nil {
		t.Fatalf("erro ao excluir bloco: %v", err)
	}
}
