package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"sorteio_samuel/internal/auth"
	"sorteio_samuel/internal/raffle"
	"sorteio_samuel/internal/receipts"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type SQLiteRepository struct {
	db *sql.DB
	mu sync.Mutex // Proteção adicional para controle de concorrência em nível de Go
}

// NewSQLiteRepository conecta ao SQLite, ativa o modo WAL e cria as tabelas caso não existam.
func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create db directory: %w", err)
		}
	}

	dsn := fmt.Sprintf("%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	db.SetMaxOpenConns(1) // Recomendado para SQLite para serializar escritas e evitar lock contention
	db.SetMaxIdleConns(1)

	repo := &SQLiteRepository{db: db}
	if err := repo.migrate(context.Background()); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return repo, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepository) migrate(ctx context.Context) error {
	return RunMigrations(ctx, r.db)
}

func (r *SQLiteRepository) ListLandingBlocks(ctx context.Context) ([]raffle.LandingBlock, error) {
	query := `
	SELECT id, type, title, content, display_order, active, updated_at
	FROM landing_blocks
	WHERE active = 1
	ORDER BY display_order ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list landing blocks: %w", err)
	}
	defer rows.Close()

	blocks := make([]raffle.LandingBlock, 0)
	for rows.Next() {
		var b raffle.LandingBlock
		if err := rows.Scan(&b.ID, &b.Type, &b.Title, &b.Content, &b.DisplayOrder, &b.Active, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan landing block: %w", err)
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

func scanRaffle(scanner interface{ Scan(dest ...any) error }) (*raffle.Raffle, error) {
	var rf raffle.Raffle
	var rangeMode, status string
	var rangeEnd, winnerNumber sql.NullInt64
	var startsAt, endsAt, drawnAt sql.NullTime
	var drawMethod sql.NullString

	err := scanner.Scan(
		&rf.ID, &rf.Title, &rf.Description, &rf.CoverImageURL, &rf.TicketPrice,
		&rangeMode, &rf.RangeStart, &rangeEnd, &rf.LastAllocatedNumber, &status,
		&startsAt, &endsAt, &winnerNumber, &drawMethod, &rf.DrawNotes, &drawnAt,
		&rf.MetadataJSON, &rf.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	rf.RangeMode = raffle.RangeMode(rangeMode)
	rf.Status = raffle.RaffleStatus(status)
	if rangeEnd.Valid {
		v := int(rangeEnd.Int64)
		rf.RangeEnd = &v
	}
	if winnerNumber.Valid {
		v := int(winnerNumber.Int64)
		rf.WinnerNumber = &v
	}
	if startsAt.Valid {
		t := startsAt.Time
		rf.StartsAt = &t
	}
	if endsAt.Valid {
		t := endsAt.Time
		rf.EndsAt = &t
	}
	if drawnAt.Valid {
		t := drawnAt.Time
		rf.DrawnAt = &t
	}
	if drawMethod.Valid {
		rf.DrawMethod = drawMethod.String
	}

	return &rf, nil
}

func (r *SQLiteRepository) ListPublicRaffles(ctx context.Context) ([]raffle.Raffle, error) {
	query := `
	SELECT id, title, description, cover_image_url, ticket_price,
	       range_mode, range_start, range_end, last_allocated_number, status,
	       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
	       metadata_json, created_at
	FROM raffles
	WHERE status != 'draft'
	ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list public raffles: %w", err)
	}
	defer rows.Close()

	raffles := make([]raffle.Raffle, 0)
	for rows.Next() {
		rf, err := scanRaffle(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan raffle: %w", err)
		}
		raffles = append(raffles, *rf)
	}
	return raffles, nil
}

func (r *SQLiteRepository) GetRaffleByID(ctx context.Context, id string) (*raffle.Raffle, error) {
	query := `
	SELECT id, title, description, cover_image_url, ticket_price,
	       range_mode, range_start, range_end, last_allocated_number, status,
	       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
	       metadata_json, created_at
	FROM raffles
	WHERE id = ?`

	rf, err := scanRaffle(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get raffle %s: %w", id, err)
	}
	return rf, nil
}

func (r *SQLiteRepository) CheckAndReserve(ctx context.Context, number int, email, whatsapp string, amount float64, ttl time.Duration) (*raffle.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC()

	// 1. Verificar o status atual do número
	var currentStatus string
	var currentResID sql.NullString
	query := `SELECT status, current_reservation_id FROM tickets WHERE number = ?`
	err = tx.QueryRowContext(ctx, query, number).Scan(&currentStatus, &currentResID)

	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to query ticket status: %w", err)
	}

	// Se já existe e está pago, rejeita imediatamente
	if err == nil && currentStatus == string(raffle.StatusPaid) {
		return nil, fmt.Errorf("o número %d já foi comprado e pago por outro participante", number)
	}

	// Se está pendente, verifica se a reserva já expirou
	if err == nil && currentStatus == string(raffle.StatusPending) && currentResID.Valid {
		var expiresAt time.Time
		var resStatus string
		checkQuery := `SELECT status, expires_at FROM ticket_reservations WHERE id = ?`
		if err := tx.QueryRowContext(ctx, checkQuery, currentResID.String).Scan(&resStatus, &expiresAt); err == nil {
			if resStatus == string(raffle.StatusPending) && now.Before(expiresAt) {
				diff := time.Until(expiresAt).Round(time.Second)
				return nil, fmt.Errorf("o número %d está reservado aguardando pagamento (tempo restante: %s)", number, diff)
			}
			// Se já passou do expires_at, marca a reserva anterior como expirada
			_, _ = tx.ExecContext(ctx, `UPDATE ticket_reservations SET status = 'expired' WHERE id = ?`, currentResID.String)
		}
	}

	// 2. Criar a nova reserva
	reservationID := uuid.NewString()
	expiresAt := now.Add(ttl)
	extRef := raffle.FormatExternalReference(number)

	insertRes := `
	INSERT INTO ticket_reservations (
		id, number, buyer_email, buyer_whatsapp, amount,
		external_reference, status, created_at, expires_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = tx.ExecContext(ctx, insertRes,
		reservationID,
		number,
		email,
		whatsapp,
		amount,
		extRef,
		string(raffle.StatusPending),
		now,
		expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert reservation: %w", err)
	}

	// 3. Atualizar ou criar o registro em tickets
	upsertTicket := `
	INSERT INTO tickets (number, status, current_reservation_id, updated_at)
	VALUES (?, 'pending', ?, ?)
	ON CONFLICT(number) DO UPDATE SET
		status = 'pending',
		current_reservation_id = excluded.current_reservation_id,
		updated_at = excluded.updated_at`

	_, err = tx.ExecContext(ctx, upsertTicket, number, reservationID, now)
	if err != nil {
		return nil, fmt.Errorf("failed to update ticket status: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit reservation transaction: %w", err)
	}

	return &raffle.Reservation{
		ID:                reservationID,
		Number:            number,
		BuyerEmail:        email,
		BuyerWhatsApp:     whatsapp,
		Amount:            amount,
		ExternalReference: extRef,
		Status:            raffle.StatusPending,
		CreatedAt:         now,
		ExpiresAt:         expiresAt,
	}, nil
}

func (r *SQLiteRepository) SavePaymentInfo(ctx context.Context, reservationID, transactionID, qrCode, qrCodeBase64, ticketURL string) error {
	query := `
	UPDATE ticket_reservations
	SET transaction_id = ?, qr_code = ?, qr_code_base64 = ?, ticket_url = ?
	WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, transactionID, qrCode, qrCodeBase64, ticketURL, reservationID)
	return err
}

func (r *SQLiteRepository) CancelReservation(ctx context.Context, reservationID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_reservations
		SET status = 'cancelled'
		WHERE id = ? AND status = 'pending'`, reservationID); err != nil {
		return fmt.Errorf("failed to cancel reservation: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets
		SET status = 'available', current_reservation_id = NULL, updated_at = ?
		WHERE status = 'pending' AND current_reservation_id = ?`, now, reservationID); err != nil {
		return fmt.Errorf("failed to release cancelled ticket: %w", err)
	}

	return tx.Commit()
}

func (r *SQLiteRepository) ConfirmPayment(ctx context.Context, transactionID, externalRef string) (*raffle.Reservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start confirmation transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC()

	var res raffle.Reservation
	var paidAt sql.NullTime
	var txID sql.NullString

	query := `
	SELECT id, number, buyer_email, buyer_whatsapp, amount, transaction_id, external_reference,
	       qr_code, qr_code_base64, ticket_url, status, created_at, expires_at, paid_at
	FROM ticket_reservations
	WHERE transaction_id = ? OR external_reference = ?
	ORDER BY created_at DESC LIMIT 1`

	row := tx.QueryRowContext(ctx, query, transactionID, externalRef)
	var qrCode, qrCodeB64, ticketURL sql.NullString
	err = row.Scan(
		&res.ID, &res.Number, &res.BuyerEmail, &res.BuyerWhatsApp, &res.Amount,
		&txID, &res.ExternalReference, &qrCode, &qrCodeB64, &ticketURL,
		&res.Status, &res.CreatedAt, &res.ExpiresAt, &paidAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			// Criação sob demanda caso não exista registro anterior (resiliência)
			if num, ok := raffle.ParseExternalReference(externalRef); ok {
				res.ID = uuid.NewString()
				res.Number = num
				res.TransactionID = transactionID
				res.ExternalReference = externalRef
				res.Status = raffle.StatusPaid
				res.CreatedAt = now
				res.ExpiresAt = now
				res.PaidAt = &now

				_, _ = tx.ExecContext(ctx, `
				INSERT INTO ticket_reservations (id, number, buyer_email, buyer_whatsapp, amount, transaction_id, external_reference, status, created_at, expires_at, paid_at)
				VALUES (?, ?, '', '', 1.00, ?, ?, 'paid', ?, ?, ?)`,
					res.ID, num, transactionID, externalRef, now, now, now,
				)

				_, _ = tx.ExecContext(ctx, `
				INSERT INTO tickets (number, status, current_reservation_id, updated_at)
				VALUES (?, 'paid', ?, ?)
				ON CONFLICT(number) DO UPDATE SET status = 'paid', current_reservation_id = excluded.current_reservation_id, updated_at = excluded.updated_at`,
					num, res.ID, now,
				)

				if err := tx.Commit(); err != nil {
					return nil, err
				}
				return &res, nil
			}
			return nil, fmt.Errorf("reserva não encontrada para transaction_id=%s external_ref=%s", transactionID, externalRef)
		}
		return nil, fmt.Errorf("failed to query reservation: %w", err)
	}

	if txID.Valid {
		res.TransactionID = txID.String
	}
	if qrCode.Valid {
		res.QRCode = qrCode.String
	}
	if qrCodeB64.Valid {
		res.QRCodeBase64 = qrCodeB64.String
	}
	if ticketURL.Valid {
		res.TicketURL = ticketURL.String
	}

	// 2. Atualizar a reserva para 'paid'
	updateRes := `
	UPDATE ticket_reservations
	SET status = 'paid', paid_at = ?, transaction_id = ?
	WHERE id = ?`
	if _, err := tx.ExecContext(ctx, updateRes, now, transactionID, res.ID); err != nil {
		return nil, fmt.Errorf("failed to update reservation to paid: %w", err)
	}

	// 3. Atualizar o bilhete na tabela mestra para 'paid'
	updateTicket := `
	UPDATE tickets
	SET status = 'paid', current_reservation_id = ?, updated_at = ?
	WHERE number = ?`
	if _, err := tx.ExecContext(ctx, updateTicket, res.ID, now, res.Number); err != nil {
		return nil, fmt.Errorf("failed to update ticket to paid: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit confirm transaction: %w", err)
	}

	res.Status = raffle.StatusPaid
	res.PaidAt = &now
	return &res, nil
}

func (r *SQLiteRepository) ListTickets(ctx context.Context) ([]raffle.TicketView, error) {
	now := time.Now().UTC()

	// Consulta combinando tickets com a reserva ativa
	query := `
	SELECT t.number, t.status, t.updated_at,
	       r.buyer_email, r.buyer_whatsapp, r.amount, r.transaction_id,
	       r.external_reference, r.qr_code, r.qr_code_base64, r.ticket_url,
	       r.status, r.expires_at
	FROM tickets t
	LEFT JOIN ticket_reservations r ON t.current_reservation_id = r.id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query tickets: %w", err)
	}
	defer rows.Close()

	ticketMap := make(map[int]raffle.TicketView)

	for rows.Next() {
		var num int
		var tStatus string
		var updatedAt time.Time
		var email, whatsapp, txID, extRef, qrCode, qrB64, ticketURL, rStatus sql.NullString
		var amount sql.NullFloat64
		var expiresAt sql.NullTime

		err := rows.Scan(
			&num, &tStatus, &updatedAt,
			&email, &whatsapp, &amount, &txID,
			&extRef, &qrCode, &qrB64, &ticketURL,
			&rStatus, &expiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ticket: %w", err)
		}

		status := raffle.NumberStatus(tStatus)

		// Se está marcado como pending mas já expirou, na visualização ele volta a ser available
		if status == raffle.StatusPending && expiresAt.Valid && now.After(expiresAt.Time) {
			status = raffle.StatusAvailable
		}

		view := raffle.TicketView{
			Number:    num,
			Status:    status,
			UpdatedAt: updatedAt,
		}

		if status != raffle.StatusAvailable {
			if email.Valid {
				view.BuyerEmail = email.String
			}
			if whatsapp.Valid {
				view.BuyerWhatsApp = whatsapp.String
			}
			if amount.Valid {
				view.Amount = amount.Float64
			}
			if txID.Valid {
				view.TransactionID = txID.String
			}
			if extRef.Valid {
				view.ExternalReference = extRef.String
			}
			if qrCode.Valid {
				view.QRCode = qrCode.String
			}
			if qrB64.Valid {
				view.QRCodeBase64 = qrB64.String
			}
			if ticketURL.Valid {
				view.TicketURL = ticketURL.String
			}
			if expiresAt.Valid {
				view.ExpiresAt = &expiresAt.Time
			}
		}

		ticketMap[num] = view
	}

	result := make([]raffle.TicketView, 0, 100)
	for i := 1; i <= 100; i++ {
		if t, ok := ticketMap[i]; ok {
			result = append(result, t)
		} else {
			result = append(result, raffle.TicketView{
				Number:    i,
				Status:    raffle.StatusAvailable,
				UpdatedAt: now,
			})
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Number < result[j].Number
	})

	return result, nil
}

func (r *SQLiteRepository) ExpireOldReservations(ctx context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// 1. Identificar e expirar reservas pendentes que passaram de 3 minutos
	query := `
	UPDATE ticket_reservations
	SET status = 'expired'
	WHERE status = 'pending' AND expires_at <= ?`

	res, err := tx.ExecContext(ctx, query, now)
	if err != nil {
		return 0, fmt.Errorf("failed to expire reservations: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()

	// 2. Liberar bilhetes em tickets que estavam vinculados a reservas que expiraram
	updateTickets := `
	UPDATE tickets
	SET status = 'available', current_reservation_id = NULL, updated_at = ?
	WHERE status = 'pending' AND current_reservation_id IN (
		SELECT id FROM ticket_reservations WHERE status = 'expired'
	)`
	_, err = tx.ExecContext(ctx, updateTickets, now)
	if err != nil {
		return 0, fmt.Errorf("failed to free expired tickets: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// ============================================================================
// Fase 2 — Usuários, Autenticação e Perfil
// ============================================================================

func (r *SQLiteRepository) CreateUser(ctx context.Context, user raffle.User) (*raffle.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	if user.ID == "" {
		user.ID = uuid.NewString()
	}
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	user.CPF = auth.SanitizeCPF(user.CPF)
	user.Name = strings.TrimSpace(user.Name)
	user.WhatsApp = strings.TrimSpace(user.WhatsApp)
	if user.Role == "" {
		user.Role = raffle.UserRoleUser
	}
	user.CreatedAt = now
	user.UpdatedAt = now

	query := `
	INSERT INTO users (id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Name, user.CPF, user.Email, user.WhatsApp,
		user.PasswordHash, string(user.Role), user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		errMsg := strings.ToLower(err.Error())
		if strings.Contains(errMsg, "unique") {
			if strings.Contains(errMsg, "cpf") {
				return nil, fmt.Errorf("já existe uma conta cadastrada com este CPF")
			}
			if strings.Contains(errMsg, "email") {
				return nil, fmt.Errorf("já existe uma conta cadastrada com este e-mail")
			}
			return nil, fmt.Errorf("CPF ou e-mail já cadastrado")
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

func scanUser(scanner interface{ Scan(dest ...any) error }) (*raffle.User, error) {
	var u raffle.User
	var role string
	err := scanner.Scan(&u.ID, &u.Name, &u.CPF, &u.Email, &u.WhatsApp, &u.PasswordHash, &role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	u.Role = raffle.UserRole(role)
	return &u, nil
}

func (r *SQLiteRepository) GetUserByID(ctx context.Context, id string) (*raffle.User, error) {
	query := `
	SELECT id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at
	FROM users WHERE id = ?`
	u, err := scanUser(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return u, nil
}

func (r *SQLiteRepository) GetUserByEmailOrCPF(ctx context.Context, identifier string) (*raffle.User, error) {
	trimmed := strings.TrimSpace(identifier)
	emailNorm := strings.ToLower(trimmed)
	cpfDigits := auth.SanitizeCPF(trimmed)

	query := `
	SELECT id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at
	FROM users WHERE email = ? OR (cpf != '' AND cpf = ?) LIMIT 1`

	u, err := scanUser(r.db.QueryRowContext(ctx, query, emailNorm, cpfDigits))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by email or cpf: %w", err)
	}
	return u, nil
}

func (r *SQLiteRepository) UpdateUserProfile(ctx context.Context, id, name, email, whatsapp string) (*raffle.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	emailNorm := strings.ToLower(strings.TrimSpace(email))
	nameTrim := strings.TrimSpace(name)
	whatsTrim := strings.TrimSpace(whatsapp)

	query := `
	UPDATE users
	SET name = ?, email = ?, whatsapp = ?, updated_at = ?
	WHERE id = ?`

	_, err := r.db.ExecContext(ctx, query, nameTrim, emailNorm, whatsTrim, now, id)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, fmt.Errorf("este e-mail já está em uso por outra conta")
		}
		return nil, fmt.Errorf("failed to update user profile: %w", err)
	}

	return r.GetUserByID(ctx, id)
}

func (r *SQLiteRepository) UpdateUserPassword(ctx context.Context, id, passwordHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, err := r.db.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`, passwordHash, time.Now().UTC(), id)
	return err
}

func (r *SQLiteRepository) ListReservationsByEmail(ctx context.Context, email string) ([]raffle.Reservation, error) {
	emailNorm := strings.ToLower(strings.TrimSpace(email))
	query := `
	SELECT id, number, buyer_email, buyer_whatsapp, amount, transaction_id, external_reference,
	       qr_code, qr_code_base64, ticket_url, status, created_at, expires_at, paid_at
	FROM ticket_reservations
	WHERE LOWER(buyer_email) = ?
	ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, emailNorm)
	if err != nil {
		return nil, fmt.Errorf("failed to list reservations by email: %w", err)
	}
	defer rows.Close()

	now := time.Now().UTC()
	result := make([]raffle.Reservation, 0)
	for rows.Next() {
		var res raffle.Reservation
		var txID, qrCode, qrB64, ticketURL sql.NullString
		var paidAt sql.NullTime
		if err := rows.Scan(
			&res.ID, &res.Number, &res.BuyerEmail, &res.BuyerWhatsApp, &res.Amount,
			&txID, &res.ExternalReference, &qrCode, &qrB64, &ticketURL,
			&res.Status, &res.CreatedAt, &res.ExpiresAt, &paidAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan user reservation: %w", err)
		}
		if txID.Valid {
			res.TransactionID = txID.String
		}
		if qrCode.Valid {
			res.QRCode = qrCode.String
		}
		if qrB64.Valid {
			res.QRCodeBase64 = qrB64.String
		}
		if ticketURL.Valid {
			res.TicketURL = ticketURL.String
		}
		if paidAt.Valid {
			t := paidAt.Time
			res.PaidAt = &t
		}
		if res.Status == raffle.StatusPending && now.After(res.ExpiresAt) {
			res.Status = raffle.StatusExpired
		}
		result = append(result, res)
	}
	return result, nil
}

func (r *SQLiteRepository) CountAdmins(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users WHERE role = 'admin'`).Scan(&count)
	return count, err
}

// ============================================================================
// Fase 3 — Pedidos Multi-Números, Alocação Ilimitada e Comprovantes HMAC-SHA256
// ============================================================================

func scanOrder(scanner interface{ Scan(dest ...any) error }) (*raffle.Order, error) {
	var o raffle.Order
	var status string
	var mpPaymentID, qrCode, qrB64, ticketURL sql.NullString
	var paidAt sql.NullTime

	err := scanner.Scan(
		&o.ID, &o.RaffleID, &o.UserID, &o.TotalAmount, &o.Quantity, &o.Origin,
		&mpPaymentID, &qrCode, &qrB64, &ticketURL, &status,
		&o.CreatedAt, &o.ExpiresAt, &paidAt,
	)
	if err != nil {
		return nil, err
	}

	o.Status = raffle.OrderStatus(status)
	if mpPaymentID.Valid {
		o.MPPaymentID = mpPaymentID.String
	}
	if qrCode.Valid {
		o.QRCode = qrCode.String
	}
	if qrB64.Valid {
		o.QRCodeBase64 = qrB64.String
	}
	if ticketURL.Valid {
		o.TicketURL = ticketURL.String
	}
	if paidAt.Valid {
		t := paidAt.Time
		o.PaidAt = &t
	}
	return &o, nil
}

func scanEnrichedReceipt(scanner interface{ Scan(dest ...any) error }) (*raffle.Receipt, error) {
	var rc raffle.Receipt
	var raffleTitle, buyerName, buyerCPF, buyerEmail, buyerWhatsApp sql.NullString
	err := scanner.Scan(
		&rc.ID, &rc.TicketID, &rc.RaffleID, &rc.OrderID, &rc.UserID,
		&rc.Number, &rc.AuthHash, &rc.WhatsAppStatus, &rc.IssuedAt,
		&raffleTitle, &buyerName, &buyerCPF, &buyerEmail, &buyerWhatsApp,
	)
	if err != nil {
		return nil, err
	}
	if raffleTitle.Valid {
		rc.RaffleTitle = raffleTitle.String
	}
	if buyerName.Valid {
		rc.BuyerName = buyerName.String
	}
	if buyerCPF.Valid {
		rc.BuyerCPF = buyerCPF.String
	}
	if buyerEmail.Valid {
		rc.BuyerEmail = buyerEmail.String
	}
	if buyerWhatsApp.Valid {
		rc.BuyerWhatsApp = buyerWhatsApp.String
	}
	return &rc, nil
}

func (r *SQLiteRepository) ListRaffleTickets(ctx context.Context, raffleID string) ([]raffle.RaffleTicket, error) {
	now := time.Now().UTC()
	query := `
	SELECT rt.id, rt.raffle_id, rt.number, rt.order_id, rt.user_id, rt.status, rt.updated_at, o.expires_at
	FROM raffle_tickets rt
	LEFT JOIN orders o ON rt.order_id = o.id
	WHERE rt.raffle_id = ?
	ORDER BY rt.number ASC`

	rows, err := r.db.QueryContext(ctx, query, raffleID)
	if err != nil {
		return nil, fmt.Errorf("failed to list raffle tickets: %w", err)
	}
	defer rows.Close()

	result := make([]raffle.RaffleTicket, 0)
	for rows.Next() {
		var t raffle.RaffleTicket
		var status string
		var expiresAt sql.NullTime
		if err := rows.Scan(&t.ID, &t.RaffleID, &t.Number, &t.OrderID, &t.UserID, &status, &t.UpdatedAt, &expiresAt); err != nil {
			return nil, fmt.Errorf("failed to scan raffle ticket: %w", err)
		}
		t.Status = raffle.NumberStatus(status)
		if expiresAt.Valid {
			exp := expiresAt.Time
			t.ExpiresAt = &exp
			// Ignora tickets pendentes cuja reserva já expirou
			if t.Status == raffle.StatusPending && now.After(exp) {
				continue
			}
		}
		result = append(result, t)
	}
	return result, nil
}

func (r *SQLiteRepository) CreateFixedOrderTx(ctx context.Context, raffleID, userID string, numbers []int, ttl time.Duration) (*raffle.OrderDetails, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(numbers) == 0 {
		return nil, fmt.Errorf("%w: selecione ao menos um número", raffle.ErrInvalidOrderInput)
	}

	// Deduplicar e ordenar números
	seen := make(map[int]struct{}, len(numbers))
	uniqueNums := make([]int, 0, len(numbers))
	for _, n := range numbers {
		if _, ok := seen[n]; !ok {
			seen[n] = struct{}{}
			uniqueNums = append(uniqueNums, n)
		}
	}
	sort.Ints(uniqueNums)

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start fixed order transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Truncate(time.Second)

	rf, err := scanRaffle(tx.QueryRowContext(ctx, `
		SELECT id, title, description, cover_image_url, ticket_price,
		       range_mode, range_start, range_end, last_allocated_number, status,
		       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
		       metadata_json, created_at
		FROM raffles WHERE id = ?`, raffleID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, raffle.ErrRaffleNotFound
		}
		return nil, fmt.Errorf("failed to load raffle: %w", err)
	}
	if rf.Status != raffle.RaffleStatusActive {
		return nil, raffle.ErrRaffleNotActive
	}
	if rf.RangeMode != raffle.RangeModeFixed || rf.RangeEnd == nil {
		return nil, fmt.Errorf("%w: este sorteio não utiliza seleção manual de números", raffle.ErrInvalidOrderInput)
	}

	for _, n := range uniqueNums {
		if n < rf.RangeStart || n > *rf.RangeEnd {
			return nil, fmt.Errorf("%w: número %d fora da faixa permitida (%d a %d)", raffle.ErrInvalidOrderInput, n, rf.RangeStart, *rf.RangeEnd)
		}
	}

	// Limpar pedidos pendentes expirados deste sorteio antes de validar disponibilidade
	if _, err := tx.ExecContext(ctx, `
		UPDATE orders SET status = 'expired'
		WHERE raffle_id = ? AND status = 'pending' AND expires_at <= ?`, raffleID, now); err != nil {
		return nil, fmt.Errorf("failed to expire stale orders: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM raffle_tickets
		WHERE raffle_id = ? AND status = 'pending' AND order_id IN (
			SELECT id FROM orders WHERE raffle_id = ? AND status = 'expired'
		)`, raffleID, raffleID); err != nil {
		return nil, fmt.Errorf("failed to clean expired raffle tickets: %w", err)
	}

	// Verificar disponibilidade de todos os números selecionados
	unavailable := make([]int, 0)
	for _, n := range uniqueNums {
		var existingStatus string
		err := tx.QueryRowContext(ctx, `SELECT status FROM raffle_tickets WHERE raffle_id = ? AND number = ?`, raffleID, n).Scan(&existingStatus)
		if err == nil {
			unavailable = append(unavailable, n)
		} else if err != sql.ErrNoRows {
			return nil, fmt.Errorf("failed to check number %d availability: %w", n, err)
		}
	}
	if len(unavailable) > 0 {
		return nil, fmt.Errorf("%w: números indisponíveis %v", raffle.ErrNumbersUnavailable, unavailable)
	}

	orderID := uuid.NewString()
	expiresAt := now.Add(ttl)
	totalAmount := math.Round(float64(len(uniqueNums))*rf.TicketPrice*100) / 100

	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (
			id, raffle_id, user_id, total_amount, quantity, origin, status, created_at, expires_at
		) VALUES (?, ?, ?, ?, ?, 'online_pix', 'pending', ?, ?)`,
		orderID, raffleID, userID, totalAmount, len(uniqueNums), now, expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert fixed order: %w", err)
	}

	tickets := make([]raffle.RaffleTicket, 0, len(uniqueNums))
	for _, n := range uniqueNums {
		tID := uuid.NewString()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO raffle_tickets (id, raffle_id, number, order_id, user_id, status, updated_at)
			VALUES (?, ?, ?, ?, ?, 'pending', ?)`,
			tID, raffleID, n, orderID, userID, now,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert raffle ticket %d: %w", n, err)
		}
		exp := expiresAt
		tickets = append(tickets, raffle.RaffleTicket{
			ID:        tID,
			RaffleID:  raffleID,
			Number:    n,
			OrderID:   orderID,
			UserID:    userID,
			Status:    raffle.StatusPending,
			ExpiresAt: &exp,
			UpdatedAt: now,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit fixed order: %w", err)
	}

	return &raffle.OrderDetails{
		Order: raffle.Order{
			ID:          orderID,
			RaffleID:    raffleID,
			UserID:      userID,
			TotalAmount: totalAmount,
			Quantity:    len(uniqueNums),
			Origin:      "online_pix",
			Status:      raffle.OrderStatusPending,
			CreatedAt:   now,
			ExpiresAt:   expiresAt,
		},
		Tickets:  tickets,
		Receipts: []raffle.Receipt{},
	}, nil
}

func (r *SQLiteRepository) CreateUnlimitedOrderTx(ctx context.Context, raffleID, userID string, quantity int, ttl time.Duration) (*raffle.OrderDetails, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if quantity < 1 || quantity > 500 {
		return nil, fmt.Errorf("%w: a quantidade de cotas deve estar entre 1 e 500", raffle.ErrInvalidOrderInput)
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start unlimited order transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Truncate(time.Second)

	rf, err := scanRaffle(tx.QueryRowContext(ctx, `
		SELECT id, title, description, cover_image_url, ticket_price,
		       range_mode, range_start, range_end, last_allocated_number, status,
		       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
		       metadata_json, created_at
		FROM raffles WHERE id = ?`, raffleID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, raffle.ErrRaffleNotFound
		}
		return nil, fmt.Errorf("failed to load raffle: %w", err)
	}
	if rf.Status != raffle.RaffleStatusActive {
		return nil, raffle.ErrRaffleNotActive
	}
	if rf.RangeMode != raffle.RangeModeUnlimited {
		return nil, fmt.Errorf("%w: este sorteio exige escolha manual de números", raffle.ErrInvalidOrderInput)
	}

	startNum := rf.LastAllocatedNumber + 1
	if startNum < rf.RangeStart {
		startNum = rf.RangeStart
	}
	endNum := startNum + quantity - 1

	if _, err := tx.ExecContext(ctx, `UPDATE raffles SET last_allocated_number = ? WHERE id = ?`, endNum, raffleID); err != nil {
		return nil, fmt.Errorf("failed to update last_allocated_number: %w", err)
	}

	orderID := uuid.NewString()
	expiresAt := now.Add(ttl)
	totalAmount := math.Round(float64(quantity)*rf.TicketPrice*100) / 100

	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (
			id, raffle_id, user_id, total_amount, quantity, origin, status, created_at, expires_at
		) VALUES (?, ?, ?, ?, ?, 'online_pix', 'pending', ?, ?)`,
		orderID, raffleID, userID, totalAmount, quantity, now, expiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert unlimited order: %w", err)
	}

	tickets := make([]raffle.RaffleTicket, 0, quantity)
	for n := startNum; n <= endNum; n++ {
		tID := uuid.NewString()
		_, err = tx.ExecContext(ctx, `
			INSERT INTO raffle_tickets (id, raffle_id, number, order_id, user_id, status, updated_at)
			VALUES (?, ?, ?, ?, ?, 'pending', ?)`,
			tID, raffleID, n, orderID, userID, now,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert unlimited ticket %d: %w", n, err)
		}
		exp := expiresAt
		tickets = append(tickets, raffle.RaffleTicket{
			ID:        tID,
			RaffleID:  raffleID,
			Number:    n,
			OrderID:   orderID,
			UserID:    userID,
			Status:    raffle.StatusPending,
			ExpiresAt: &exp,
			UpdatedAt: now,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit unlimited order: %w", err)
	}

	return &raffle.OrderDetails{
		Order: raffle.Order{
			ID:          orderID,
			RaffleID:    raffleID,
			UserID:      userID,
			TotalAmount: totalAmount,
			Quantity:    quantity,
			Origin:      "online_pix",
			Status:      raffle.OrderStatusPending,
			CreatedAt:   now,
			ExpiresAt:   expiresAt,
		},
		Tickets:  tickets,
		Receipts: []raffle.Receipt{},
	}, nil
}

func (r *SQLiteRepository) SaveOrderPaymentInfo(ctx context.Context, orderID, mpPaymentID, qrCode, qrCodeBase64, ticketURL string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, err := r.db.ExecContext(ctx, `
		UPDATE orders
		SET mp_payment_id = ?, qr_code = ?, qr_code_base64 = ?, ticket_url = ?
		WHERE id = ?`,
		mpPaymentID, qrCode, qrCodeBase64, ticketURL, orderID,
	)
	return err
}

func (r *SQLiteRepository) CancelOrder(ctx context.Context, orderID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		UPDATE orders
		SET status = 'cancelled'
		WHERE id = ? AND status = 'pending'`, orderID); err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM raffle_tickets
		WHERE order_id = ? AND status = 'pending'`, orderID); err != nil {
		return fmt.Errorf("failed to release cancelled order tickets: %w", err)
	}

	return tx.Commit()
}

func (r *SQLiteRepository) ConfirmOrderPayment(ctx context.Context, mpPaymentID, externalRef, hmacSecret string) (*raffle.OrderDetails, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start confirm order transaction: %w", err)
	}
	defer tx.Rollback()

	parsedOrderID, _ := raffle.ParseOrderExternalReference(externalRef)

	var order *raffle.Order
	if parsedOrderID != "" {
		order, err = scanOrder(tx.QueryRowContext(ctx, `
			SELECT id, raffle_id, user_id, total_amount, quantity, origin,
			       mp_payment_id, qr_code, qr_code_base64, ticket_url, status,
			       created_at, expires_at, paid_at
			FROM orders WHERE id = ?`, parsedOrderID))
	} else if mpPaymentID != "" {
		order, err = scanOrder(tx.QueryRowContext(ctx, `
			SELECT id, raffle_id, user_id, total_amount, quantity, origin,
			       mp_payment_id, qr_code, qr_code_base64, ticket_url, status,
			       created_at, expires_at, paid_at
			FROM orders WHERE mp_payment_id = ? LIMIT 1`, mpPaymentID))
	} else {
		return nil, raffle.ErrOrderNotFound
	}

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, raffle.ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to query order for confirmation: %w", err)
	}

	now := time.Now().UTC().Truncate(time.Second)

	if order.Status != raffle.OrderStatusPaid {
		finalMPID := order.MPPaymentID
		if mpPaymentID != "" {
			finalMPID = mpPaymentID
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE orders
			SET status = 'paid', paid_at = ?, mp_payment_id = ?
			WHERE id = ?`, now, finalMPID, order.ID); err != nil {
			return nil, fmt.Errorf("failed to update order to paid: %w", err)
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE raffle_tickets
			SET status = 'paid', updated_at = ?
			WHERE order_id = ?`, now, order.ID); err != nil {
			return nil, fmt.Errorf("failed to update raffle tickets to paid: %w", err)
		}

		// Carregar todos os tickets do pedido para emitir 1 comprovante individual por bilhete
		rows, err := tx.QueryContext(ctx, `
			SELECT id, number FROM raffle_tickets WHERE order_id = ? ORDER BY number ASC`, order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to load order tickets for receipts: %w", err)
		}

		type ticketRef struct {
			id     string
			number int
		}
		ticketRefs := make([]ticketRef, 0, order.Quantity)
		for rows.Next() {
			var tr ticketRef
			if err := rows.Scan(&tr.id, &tr.number); err != nil {
				rows.Close()
				return nil, err
			}
			ticketRefs = append(ticketRefs, tr)
		}
		rows.Close()

		for _, tr := range ticketRefs {
			var existing int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM receipts WHERE ticket_id = ?`, tr.id).Scan(&existing); err != nil {
				return nil, err
			}
			if existing > 0 {
				continue
			}

			authHash := receipts.ComputeAuthHash(hmacSecret, order.RaffleID, tr.number, order.UserID, order.ID, now)
			receiptID := uuid.NewString()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO receipts (
					id, ticket_id, raffle_id, order_id, user_id, number, auth_hash, whatsapp_status, issued_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, 'not_sent', ?)`,
				receiptID, tr.id, order.RaffleID, order.ID, order.UserID, tr.number, authHash, now,
			); err != nil {
				return nil, fmt.Errorf("failed to insert receipt for ticket %d: %w", tr.number, err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit confirm order transaction: %w", err)
	}

	return r.getOrderDetailsNoLock(ctx, order.ID)
}

func (r *SQLiteRepository) GetOrderDetails(ctx context.Context, orderID string) (*raffle.OrderDetails, error) {
	return r.getOrderDetailsNoLock(ctx, orderID)
}

func (r *SQLiteRepository) getOrderDetailsNoLock(ctx context.Context, orderID string) (*raffle.OrderDetails, error) {
	order, err := scanOrder(r.db.QueryRowContext(ctx, `
		SELECT id, raffle_id, user_id, total_amount, quantity, origin,
		       mp_payment_id, qr_code, qr_code_base64, ticket_url, status,
		       created_at, expires_at, paid_at
		FROM orders WHERE id = ?`, orderID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	now := time.Now().UTC()
	if order.Status == raffle.OrderStatusPending && now.After(order.ExpiresAt) {
		order.Status = raffle.OrderStatusExpired
	}

	tRows, err := r.db.QueryContext(ctx, `
		SELECT id, raffle_id, number, order_id, user_id, status, updated_at
		FROM raffle_tickets WHERE order_id = ? ORDER BY number ASC`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to load order tickets: %w", err)
	}
	defer tRows.Close()

	tickets := make([]raffle.RaffleTicket, 0)
	for tRows.Next() {
		var t raffle.RaffleTicket
		var status string
		if err := tRows.Scan(&t.ID, &t.RaffleID, &t.Number, &t.OrderID, &t.UserID, &status, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.Status = raffle.NumberStatus(status)
		exp := order.ExpiresAt
		t.ExpiresAt = &exp
		tickets = append(tickets, t)
	}

	rRows, err := r.db.QueryContext(ctx, `
		SELECT rc.id, rc.ticket_id, rc.raffle_id, rc.order_id, rc.user_id,
		       rc.number, rc.auth_hash, rc.whatsapp_status, rc.issued_at,
		       rf.title, u.name, u.cpf, u.email, u.whatsapp
		FROM receipts rc
		LEFT JOIN raffles rf ON rc.raffle_id = rf.id
		LEFT JOIN users u ON rc.user_id = u.id
		WHERE rc.order_id = ?
		ORDER BY rc.number ASC`, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to load order receipts: %w", err)
	}
	defer rRows.Close()

	receiptList := make([]raffle.Receipt, 0)
	for rRows.Next() {
		rc, err := scanEnrichedReceipt(rRows)
		if err != nil {
			return nil, err
		}
		receiptList = append(receiptList, *rc)
	}

	return &raffle.OrderDetails{
		Order:    *order,
		Tickets:  tickets,
		Receipts: receiptList,
	}, nil
}

func (r *SQLiteRepository) ListReceiptsByUser(ctx context.Context, userID string) ([]raffle.Receipt, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT rc.id, rc.ticket_id, rc.raffle_id, rc.order_id, rc.user_id,
		       rc.number, rc.auth_hash, rc.whatsapp_status, rc.issued_at,
		       rf.title, u.name, u.cpf, u.email, u.whatsapp
		FROM receipts rc
		LEFT JOIN raffles rf ON rc.raffle_id = rf.id
		LEFT JOIN users u ON rc.user_id = u.id
		WHERE rc.user_id = ?
		ORDER BY rc.issued_at DESC, rc.number ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list user receipts: %w", err)
	}
	defer rows.Close()

	result := make([]raffle.Receipt, 0)
	for rows.Next() {
		rc, err := scanEnrichedReceipt(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rc)
	}
	return result, nil
}

func (r *SQLiteRepository) ValidateReceiptByHash(ctx context.Context, authHash, hmacSecret string) (*raffle.ReceiptValidation, error) {
	normalized := strings.ToLower(strings.TrimSpace(authHash))
	if normalized == "" {
		return &raffle.ReceiptValidation{
			Valid:  false,
			Reason: "hash do comprovante não informado",
		}, nil
	}

	rc, err := scanEnrichedReceipt(r.db.QueryRowContext(ctx, `
		SELECT rc.id, rc.ticket_id, rc.raffle_id, rc.order_id, rc.user_id,
		       rc.number, rc.auth_hash, rc.whatsapp_status, rc.issued_at,
		       rf.title, u.name, u.cpf, u.email, u.whatsapp
		FROM receipts rc
		LEFT JOIN raffles rf ON rc.raffle_id = rf.id
		LEFT JOIN users u ON rc.user_id = u.id
		WHERE LOWER(rc.auth_hash) = ?
		LIMIT 1`, normalized))
	if err != nil {
		if err == sql.ErrNoRows {
			return &raffle.ReceiptValidation{
				Valid:  false,
				Reason: "comprovante não encontrado na base oficial",
			}, nil
		}
		return nil, fmt.Errorf("failed to query receipt by hash: %w", err)
	}

	if !receipts.VerifyAuthHash(hmacSecret, rc.RaffleID, rc.Number, rc.UserID, rc.OrderID, rc.IssuedAt, rc.AuthHash) {
		return &raffle.ReceiptValidation{
			Valid:   false,
			Reason:  "assinatura criptográfica HMAC-SHA256 inválida (possível adulteração)",
			Receipt: rc,
		}, nil
	}

	rf, _ := r.GetRaffleByID(ctx, rc.RaffleID)
	buyer, _ := r.GetUserByID(ctx, rc.UserID)

	return &raffle.ReceiptValidation{
		Valid:   true,
		Receipt: rc,
		Raffle:  rf,
		Buyer:   buyer,
	}, nil
}

func (r *SQLiteRepository) ExpireOldOrders(ctx context.Context) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE orders
		SET status = 'expired'
		WHERE status = 'pending' AND expires_at <= ?`, now)
	if err != nil {
		return 0, fmt.Errorf("failed to expire old orders: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM raffle_tickets
		WHERE status = 'pending' AND order_id IN (
			SELECT id FROM orders WHERE status = 'expired'
		)`); err != nil {
		return 0, fmt.Errorf("failed to release expired raffle tickets: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return rowsAffected, nil
}

// ============================================================================
// Fase 4 — Painel Admin: Dashboard, CRUD Sorteios, Venda Física e Apuração
// ============================================================================

func (r *SQLiteRepository) ListAllRaffles(ctx context.Context) ([]raffle.Raffle, error) {
	query := `
	SELECT id, title, description, cover_image_url, ticket_price,
	       range_mode, range_start, range_end, last_allocated_number, status,
	       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
	       metadata_json, created_at
	FROM raffles
	ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all raffles: %w", err)
	}
	defer rows.Close()

	result := make([]raffle.Raffle, 0)
	for rows.Next() {
		rf, err := scanRaffle(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan raffle: %w", err)
		}
		result = append(result, *rf)
	}
	return result, nil
}

func (r *SQLiteRepository) CreateRaffle(ctx context.Context, rf raffle.Raffle) (*raffle.Raffle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rf.Title = strings.TrimSpace(rf.Title)
	rf.Description = strings.TrimSpace(rf.Description)
	rf.CoverImageURL = strings.TrimSpace(rf.CoverImageURL)
	if rf.Title == "" {
		return nil, fmt.Errorf("%w: título do sorteio é obrigatório", raffle.ErrInvalidOrderInput)
	}
	if rf.TicketPrice <= 0 {
		return nil, fmt.Errorf("%w: o preço da cota deve ser maior que zero", raffle.ErrInvalidOrderInput)
	}
	if rf.RangeMode == "" {
		rf.RangeMode = raffle.RangeModeFixed
	}
	if rf.RangeMode != raffle.RangeModeFixed && rf.RangeMode != raffle.RangeModeUnlimited {
		return nil, fmt.Errorf("%w: modo de faixa inválido", raffle.ErrInvalidOrderInput)
	}
	if rf.RangeStart <= 0 {
		rf.RangeStart = 1
	}
	if rf.RangeMode == raffle.RangeModeFixed {
		if rf.RangeEnd == nil || *rf.RangeEnd < rf.RangeStart {
			return nil, fmt.Errorf("%w: no modo faixa fixa, o número final deve ser maior ou igual ao inicial", raffle.ErrInvalidOrderInput)
		}
	} else {
		rf.RangeEnd = nil
	}
	if rf.Status == "" {
		rf.Status = raffle.RaffleStatusActive
	}
	if rf.MetadataJSON == "" {
		rf.MetadataJSON = "{}"
	}
	if rf.ID == "" {
		rf.ID = "raffle-" + uuid.NewString()[:8]
	}
	rf.CreatedAt = time.Now().UTC().Truncate(time.Second)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO raffles (
			id, title, description, cover_image_url, ticket_price,
			range_mode, range_start, range_end, last_allocated_number, status,
			starts_at, ends_at, draw_notes, metadata_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, '', ?, ?)`,
		rf.ID, rf.Title, rf.Description, rf.CoverImageURL, rf.TicketPrice,
		string(rf.RangeMode), rf.RangeStart, rf.RangeEnd, string(rf.Status),
		rf.StartsAt, rf.EndsAt, rf.MetadataJSON, rf.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create raffle: %w", err)
	}
	return r.GetRaffleByID(ctx, rf.ID)
}

func (r *SQLiteRepository) UpdateRaffle(ctx context.Context, rf raffle.Raffle) (*raffle.Raffle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, err := r.GetRaffleByID(ctx, rf.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, raffle.ErrRaffleNotFound
	}

	title := strings.TrimSpace(rf.Title)
	if title == "" {
		title = existing.Title
	}
	desc := strings.TrimSpace(rf.Description)
	cover := strings.TrimSpace(rf.CoverImageURL)
	price := rf.TicketPrice
	if price <= 0 {
		price = existing.TicketPrice
	}
	status := rf.Status
	if status == "" {
		status = existing.Status
	}
	rangeStart := rf.RangeStart
	if rangeStart <= 0 {
		rangeStart = existing.RangeStart
	}
	rangeEnd := rf.RangeEnd
	if existing.RangeMode == raffle.RangeModeFixed && rangeEnd == nil {
		rangeEnd = existing.RangeEnd
	}
	if existing.RangeMode == raffle.RangeModeUnlimited {
		rangeEnd = nil
	}
	if existing.RangeMode == raffle.RangeModeFixed && rangeEnd != nil && *rangeEnd < rangeStart {
		return nil, fmt.Errorf("%w: número final não pode ser menor que o inicial", raffle.ErrInvalidOrderInput)
	}
	meta := rf.MetadataJSON
	if meta == "" {
		meta = existing.MetadataJSON
	}

	_, err = r.db.ExecContext(ctx, `
		UPDATE raffles
		SET title = ?, description = ?, cover_image_url = ?, ticket_price = ?,
		    status = ?, range_start = ?, range_end = ?, starts_at = ?, ends_at = ?, metadata_json = ?
		WHERE id = ?`,
		title, desc, cover, price, string(status), rangeStart, rangeEnd,
		rf.StartsAt, rf.EndsAt, meta, rf.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update raffle: %w", err)
	}
	return r.GetRaffleByID(ctx, rf.ID)
}

func (r *SQLiteRepository) GetAdminDashboard(ctx context.Context) (*raffle.AdminDashboard, error) {
	raffles, err := r.ListAllRaffles(ctx)
	if err != nil {
		return nil, err
	}

	dash := &raffle.AdminDashboard{
		Raffles: make([]raffle.RaffleMetrics, 0, len(raffles)),
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users WHERE role = 'user'`).Scan(&dash.TotalUsers)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM orders WHERE status = 'paid'`).Scan(&dash.TotalOrdersPaid)

	now := time.Now().UTC()

	for _, rf := range raffles {
		if rf.Status == raffle.RaffleStatusActive {
			dash.ActiveRaffles++
		} else if rf.Status == raffle.RaffleStatusClosed || rf.Status == raffle.RaffleStatusDrawn {
			dash.FinishedRaffles++
		}

		m := raffle.RaffleMetrics{Raffle: rf}

		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(1) FROM raffle_tickets WHERE raffle_id = ? AND status = 'paid'`, rf.ID).Scan(&m.PaidCount)

		_ = r.db.QueryRowContext(ctx, `
			SELECT COUNT(1) FROM raffle_tickets rt
			JOIN orders o ON rt.order_id = o.id
			WHERE rt.raffle_id = ? AND rt.status = 'pending' AND o.expires_at > ?`, rf.ID, now).Scan(&m.PendingCount)

		var onlineRev, physicalRev sql.NullFloat64
		_ = r.db.QueryRowContext(ctx, `
			SELECT
				COALESCE(SUM(CASE WHEN origin = 'online_pix' THEN total_amount ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN origin = 'physical_manual' THEN total_amount ELSE 0 END), 0)
			FROM orders
			WHERE raffle_id = ? AND status = 'paid'`, rf.ID).Scan(&onlineRev, &physicalRev)

		m.OnlineRevenue = math.Round(onlineRev.Float64*100) / 100
		m.PhysicalRevenue = math.Round(physicalRev.Float64*100) / 100
		m.TotalRevenue = math.Round((m.OnlineRevenue+m.PhysicalRevenue)*100) / 100

		dash.OnlineRevenue = math.Round((dash.OnlineRevenue+m.OnlineRevenue)*100) / 100
		dash.PhysicalRevenue = math.Round((dash.PhysicalRevenue+m.PhysicalRevenue)*100) / 100
		dash.TotalRevenue = math.Round((dash.TotalRevenue+m.TotalRevenue)*100) / 100
		dash.TotalTicketsPaid += m.PaidCount
		dash.TotalTicketsPending += m.PendingCount

		dash.Raffles = append(dash.Raffles, m)
	}

	return dash, nil
}

func (r *SQLiteRepository) ListRaffleParticipants(ctx context.Context, raffleID string) ([]raffle.ParticipantTicket, error) {
	now := time.Now().UTC()
	rows, err := r.db.QueryContext(ctx, `
		SELECT rt.id, rt.number, rt.status, COALESCE(o.origin, 'online_pix'), rt.order_id, rt.user_id,
		       COALESCE(u.name, ''), COALESCE(u.cpf, ''), COALESCE(u.whatsapp, ''), COALESCE(u.email, ''),
		       COALESCE(rc.auth_hash, ''), rt.updated_at, o.expires_at
		FROM raffle_tickets rt
		LEFT JOIN orders o ON rt.order_id = o.id
		LEFT JOIN users u ON rt.user_id = u.id
		LEFT JOIN receipts rc ON rc.ticket_id = rt.id
		WHERE rt.raffle_id = ?
		ORDER BY rt.number ASC`, raffleID)
	if err != nil {
		return nil, fmt.Errorf("failed to list raffle participants: %w", err)
	}
	defer rows.Close()

	result := make([]raffle.ParticipantTicket, 0)
	for rows.Next() {
		var p raffle.ParticipantTicket
		var status string
		var expiresAt sql.NullTime
		if err := rows.Scan(
			&p.TicketID, &p.Number, &status, &p.Origin, &p.OrderID, &p.UserID,
			&p.BuyerName, &p.BuyerCPF, &p.BuyerWhatsApp, &p.BuyerEmail,
			&p.ReceiptHash, &p.UpdatedAt, &expiresAt,
		); err != nil {
			return nil, err
		}
		p.Status = raffle.NumberStatus(status)
		if p.Status == raffle.StatusPending && expiresAt.Valid && now.After(expiresAt.Time) {
			continue
		}
		result = append(result, p)
	}
	return result, nil
}

func (r *SQLiteRepository) DeleteRaffle(ctx context.Context, raffleID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return fmt.Errorf("failed to start delete raffle transaction: %w", err)
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM raffles WHERE id = ?`, raffleID).Scan(&exists); err != nil {
		return fmt.Errorf("failed to check raffle existence: %w", err)
	}
	if exists == 0 {
		return raffle.ErrRaffleNotFound
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM receipts WHERE raffle_id = ?`, raffleID); err != nil {
		return fmt.Errorf("failed to delete raffle receipts: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM raffle_tickets WHERE raffle_id = ?`, raffleID); err != nil {
		return fmt.Errorf("failed to delete raffle tickets: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM orders WHERE raffle_id = ?`, raffleID); err != nil {
		return fmt.Errorf("failed to delete raffle orders: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM raffles WHERE id = ?`, raffleID); err != nil {
		return fmt.Errorf("failed to delete raffle: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit delete raffle transaction: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) CreatePhysicalSaleTx(ctx context.Context, raffleID string, buyer raffle.PhysicalBuyerInput, numbers []int, quantity int, hmacSecret string) (*raffle.OrderDetails, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start physical sale transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC().Truncate(time.Second)

	// 1. Carregar e validar sorteio
	rf, err := scanRaffle(tx.QueryRowContext(ctx, `
		SELECT id, title, description, cover_image_url, ticket_price,
		       range_mode, range_start, range_end, last_allocated_number, status,
		       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
		       metadata_json, created_at
		FROM raffles WHERE id = ?`, raffleID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, raffle.ErrRaffleNotFound
		}
		return nil, fmt.Errorf("failed to load raffle: %w", err)
	}
	if rf.Status != raffle.RaffleStatusActive {
		return nil, raffle.ErrRaffleNotActive
	}

	// 2. Resolver ou cadastrar comprador
	var targetUserID string
	if strings.TrimSpace(buyer.UserID) != "" {
		err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = ?`, strings.TrimSpace(buyer.UserID)).Scan(&targetUserID)
		if err != nil {
			return nil, fmt.Errorf("%w: usuário selecionado não encontrado", raffle.ErrInvalidOrderInput)
		}
	} else {
		cpfDigits := auth.SanitizeCPF(buyer.CPF)
		emailNorm := strings.ToLower(strings.TrimSpace(buyer.Email))
		if cpfDigits != "" || emailNorm != "" {
			_ = tx.QueryRowContext(ctx, `
				SELECT id FROM users
				WHERE (cpf != '' AND cpf = ?) OR (email != '' AND email = ?)
				LIMIT 1`, cpfDigits, emailNorm).Scan(&targetUserID)
		}
		if targetUserID == "" {
			nameTrim := strings.TrimSpace(buyer.Name)
			whatsTrim := strings.TrimSpace(buyer.WhatsApp)
			if len(nameTrim) < 2 || !auth.ValidateCPF(cpfDigits) || !strings.Contains(emailNorm, "@") || len(whatsTrim) < 8 {
				return nil, fmt.Errorf("%w: informe nome, CPF válido, WhatsApp e e-mail do comprador físico", raffle.ErrInvalidOrderInput)
			}
			randPassHash, hashErr := auth.HashPassword(uuid.NewString())
			if hashErr != nil {
				return nil, fmt.Errorf("failed to hash password for physical buyer: %w", hashErr)
			}
			targetUserID = uuid.NewString()
			_, err = tx.ExecContext(ctx, `
				INSERT INTO users (id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, 'user', ?, ?)`,
				targetUserID, nameTrim, cpfDigits, emailNorm, whatsTrim, randPassHash, now, now,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to create buyer user: %w", err)
			}
		}
	}

	// 3. Limpar reservas pendentes expiradas
	if _, err := tx.ExecContext(ctx, `
		UPDATE orders SET status = 'expired'
		WHERE raffle_id = ? AND status = 'pending' AND expires_at <= ?`, raffleID, now); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM raffle_tickets
		WHERE raffle_id = ? AND status = 'pending' AND order_id IN (
			SELECT id FROM orders WHERE raffle_id = ? AND status = 'expired'
		)`, raffleID, raffleID); err != nil {
		return nil, err
	}

	// 4. Determinar números alocados
	allocatedNumbers := make([]int, 0)
	if rf.RangeMode == raffle.RangeModeFixed {
		if len(numbers) == 0 {
			return nil, fmt.Errorf("%w: selecione ao menos um número para venda física", raffle.ErrInvalidOrderInput)
		}
		seen := make(map[int]struct{}, len(numbers))
		for _, n := range numbers {
			if _, ok := seen[n]; !ok {
				seen[n] = struct{}{}
				allocatedNumbers = append(allocatedNumbers, n)
			}
		}
		sort.Ints(allocatedNumbers)

		if rf.RangeEnd == nil {
			return nil, fmt.Errorf("%w: sorteio fixo sem faixa final configurada", raffle.ErrInvalidOrderInput)
		}
		unavailable := make([]int, 0)
		for _, n := range allocatedNumbers {
			if n < rf.RangeStart || n > *rf.RangeEnd {
				return nil, fmt.Errorf("%w: número %d fora da faixa (%d a %d)", raffle.ErrInvalidOrderInput, n, rf.RangeStart, *rf.RangeEnd)
			}
			var existingStatus string
			if err := tx.QueryRowContext(ctx, `SELECT status FROM raffle_tickets WHERE raffle_id = ? AND number = ?`, raffleID, n).Scan(&existingStatus); err == nil {
				unavailable = append(unavailable, n)
			} else if err != sql.ErrNoRows {
				return nil, err
			}
		}
		if len(unavailable) > 0 {
			return nil, fmt.Errorf("%w: números indisponíveis %v", raffle.ErrNumbersUnavailable, unavailable)
		}
	} else {
		if quantity < 1 || quantity > 500 {
			return nil, fmt.Errorf("%w: informe entre 1 e 500 cotas", raffle.ErrInvalidOrderInput)
		}
		startNum := rf.LastAllocatedNumber + 1
		if startNum < rf.RangeStart {
			startNum = rf.RangeStart
		}
		endNum := startNum + quantity - 1
		if _, err := tx.ExecContext(ctx, `UPDATE raffles SET last_allocated_number = ? WHERE id = ?`, endNum, raffleID); err != nil {
			return nil, err
		}
		for n := startNum; n <= endNum; n++ {
			allocatedNumbers = append(allocatedNumbers, n)
		}
	}

	// 5. Inserir pedido pago (physical_manual), bilhetes pagos e comprovantes HMAC-SHA256
	orderID := uuid.NewString()
	totalAmount := math.Round(float64(len(allocatedNumbers))*rf.TicketPrice*100) / 100

	_, err = tx.ExecContext(ctx, `
		INSERT INTO orders (
			id, raffle_id, user_id, total_amount, quantity, origin, status, created_at, expires_at, paid_at
		) VALUES (?, ?, ?, ?, ?, 'physical_manual', 'paid', ?, ?, ?)`,
		orderID, raffleID, targetUserID, totalAmount, len(allocatedNumbers), now, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert physical order: %w", err)
	}

	for _, n := range allocatedNumbers {
		tID := uuid.NewString()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO raffle_tickets (id, raffle_id, number, order_id, user_id, status, updated_at)
			VALUES (?, ?, ?, ?, ?, 'paid', ?)`,
			tID, raffleID, n, orderID, targetUserID, now,
		); err != nil {
			return nil, fmt.Errorf("failed to insert physical ticket %d: %w", n, err)
		}

		authHash := receipts.ComputeAuthHash(hmacSecret, raffleID, n, targetUserID, orderID, now)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO receipts (
				id, ticket_id, raffle_id, order_id, user_id, number, auth_hash, whatsapp_status, issued_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, 'not_sent', ?)`,
			uuid.NewString(), tID, raffleID, orderID, targetUserID, n, authHash, now,
		); err != nil {
			return nil, fmt.Errorf("failed to insert physical receipt %d: %w", n, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit physical sale: %w", err)
	}

	return r.getOrderDetailsNoLock(ctx, orderID)
}

func (r *SQLiteRepository) CloseRaffle(ctx context.Context, raffleID string) (*raffle.Raffle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rf, err := r.GetRaffleByID(ctx, raffleID)
	if err != nil {
		return nil, err
	}
	if rf == nil {
		return nil, raffle.ErrRaffleNotFound
	}
	if rf.Status == raffle.RaffleStatusDrawn {
		return nil, raffle.ErrRaffleAlreadyDrawn
	}

	if _, err := r.db.ExecContext(ctx, `UPDATE raffles SET status = 'closed' WHERE id = ?`, raffleID); err != nil {
		return nil, fmt.Errorf("failed to close raffle: %w", err)
	}
	return r.GetRaffleByID(ctx, raffleID)
}

func (r *SQLiteRepository) DrawRaffleWinner(ctx context.Context, raffleID, method string, externalNumber *int, notes string) (*raffle.DrawResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if method != "system_random" && method != "physical_external" {
		return nil, fmt.Errorf("%w: método de apuração deve ser system_random ou physical_external", raffle.ErrInvalidOrderInput)
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf("failed to start draw transaction: %w", err)
	}
	defer tx.Rollback()

	rf, err := scanRaffle(tx.QueryRowContext(ctx, `
		SELECT id, title, description, cover_image_url, ticket_price,
		       range_mode, range_start, range_end, last_allocated_number, status,
		       starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at,
		       metadata_json, created_at
		FROM raffles WHERE id = ?`, raffleID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, raffle.ErrRaffleNotFound
		}
		return nil, err
	}
	if rf.Status == raffle.RaffleStatusDrawn {
		return nil, raffle.ErrRaffleAlreadyDrawn
	}

	type paidTicket struct {
		id     string
		number int
		userID string
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, number, user_id FROM raffle_tickets
		WHERE raffle_id = ? AND status = 'paid'
		ORDER BY number ASC`, raffleID)
	if err != nil {
		return nil, err
	}
	paidList := make([]paidTicket, 0)
	for rows.Next() {
		var pt paidTicket
		if err := rows.Scan(&pt.id, &pt.number, &pt.userID); err != nil {
			rows.Close()
			return nil, err
		}
		paidList = append(paidList, pt)
	}
	rows.Close()

	if len(paidList) == 0 {
		return nil, raffle.ErrNoPaidTickets
	}

	var winner paidTicket
	if method == "system_random" {
		nBig, err := rand.Int(rand.Reader, big.NewInt(int64(len(paidList))))
		if err != nil {
			return nil, fmt.Errorf("failed to generate secure random winner: %w", err)
		}
		winner = paidList[nBig.Int64()]
	} else {
		if externalNumber == nil || *externalNumber <= 0 {
			return nil, fmt.Errorf("%w: informe o número vencedor sorteado externamente", raffle.ErrInvalidOrderInput)
		}
		found := false
		for _, pt := range paidList {
			if pt.number == *externalNumber {
				winner = pt
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("%w: número #%d não possui pagamento confirmado neste sorteio", raffle.ErrTicketNotPaid, *externalNumber)
		}
	}

	now := time.Now().UTC().Truncate(time.Second)
	cleanNotes := strings.TrimSpace(notes)
	if _, err := tx.ExecContext(ctx, `
		UPDATE raffles
		SET status = 'drawn', winner_number = ?, draw_method = ?, draw_notes = ?, drawn_at = ?
		WHERE id = ?`,
		winner.number, method, cleanNotes, now, raffleID,
	); err != nil {
		return nil, fmt.Errorf("failed to save draw winner: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	updatedRaffle, _ := r.GetRaffleByID(ctx, raffleID)
	winnerUser, _ := r.GetUserByID(ctx, winner.userID)
	winnerReceipt, _ := scanEnrichedReceipt(r.db.QueryRowContext(ctx, `
		SELECT rc.id, rc.ticket_id, rc.raffle_id, rc.order_id, rc.user_id,
		       rc.number, rc.auth_hash, rc.whatsapp_status, rc.issued_at,
		       rf.title, u.name, u.cpf, u.email, u.whatsapp
		FROM receipts rc
		LEFT JOIN raffles rf ON rc.raffle_id = rf.id
		LEFT JOIN users u ON rc.user_id = u.id
		WHERE rc.ticket_id = ? LIMIT 1`, winner.id))

	return &raffle.DrawResult{
		Raffle:        updatedRaffle,
		WinnerNumber:  winner.number,
		WinnerUser:    winnerUser,
		WinnerReceipt: winnerReceipt,
	}, nil
}

func (r *SQLiteRepository) ListUsers(ctx context.Context, search string) ([]raffle.User, error) {
	q := strings.TrimSpace(search)
	var rows *sql.Rows
	var err error

	if q == "" {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at
			FROM users
			ORDER BY created_at DESC LIMIT 100`)
	} else {
		like := "%" + strings.ToLower(q) + "%"
		digits := auth.SanitizeCPF(q)
		if digits != "" {
			cpfLike := "%" + digits + "%"
			rows, err = r.db.QueryContext(ctx, `
				SELECT id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at
				FROM users
				WHERE LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR whatsapp LIKE ? OR (cpf != '' AND cpf LIKE ?)
				ORDER BY created_at DESC LIMIT 100`, like, like, like, cpfLike)
		} else {
			rows, err = r.db.QueryContext(ctx, `
				SELECT id, name, cpf, email, whatsapp, password_hash, role, created_at, updated_at
				FROM users
				WHERE LOWER(name) LIKE ? OR LOWER(email) LIKE ? OR whatsapp LIKE ?
				ORDER BY created_at DESC LIMIT 100`, like, like, like)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	users := make([]raffle.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, nil
}

func (r *SQLiteRepository) AdminUpdateUser(ctx context.Context, id string, input raffle.AdminUserUpdateInput) (*raffle.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, err := r.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, raffle.ErrUserNotFound
	}

	nameTrim := strings.TrimSpace(input.Name)
	cpfDigits := auth.SanitizeCPF(input.CPF)
	emailNorm := strings.ToLower(strings.TrimSpace(input.Email))
	whatsTrim := strings.TrimSpace(input.WhatsApp)
	role := input.Role
	if role == "" {
		role = existing.Role
	}

	if len(nameTrim) < 2 {
		return nil, fmt.Errorf("%w: nome deve ter ao menos 2 caracteres", raffle.ErrInvalidOrderInput)
	}
	if !auth.ValidateCPF(cpfDigits) {
		return nil, fmt.Errorf("%w: CPF inválido", raffle.ErrInvalidOrderInput)
	}
	if !strings.Contains(emailNorm, "@") {
		return nil, fmt.Errorf("%w: e-mail inválido", raffle.ErrInvalidOrderInput)
	}
	if len(whatsTrim) < 8 {
		return nil, fmt.Errorf("%w: WhatsApp inválido", raffle.ErrInvalidOrderInput)
	}
	if role != raffle.UserRoleUser && role != raffle.UserRoleAdmin {
		return nil, fmt.Errorf("%w: perfil inválido (use user ou admin)", raffle.ErrInvalidOrderInput)
	}

	// Protege contra rebaixar o único administrador ativo
	if existing.Role == raffle.UserRoleAdmin && role != raffle.UserRoleAdmin {
		adminCount, err := r.CountAdmins(ctx)
		if err != nil {
			return nil, err
		}
		if adminCount <= 1 {
			return nil, raffle.ErrLastAdminProtected
		}
	}

	now := time.Now().UTC().Truncate(time.Second)
	var execErr error
	if input.PasswordHash != "" {
		_, execErr = r.db.ExecContext(ctx, `
			UPDATE users
			SET name = ?, cpf = ?, email = ?, whatsapp = ?, role = ?, password_hash = ?, updated_at = ?
			WHERE id = ?`,
			nameTrim, cpfDigits, emailNorm, whatsTrim, string(role), input.PasswordHash, now, id,
		)
	} else {
		_, execErr = r.db.ExecContext(ctx, `
			UPDATE users
			SET name = ?, cpf = ?, email = ?, whatsapp = ?, role = ?, updated_at = ?
			WHERE id = ?`,
			nameTrim, cpfDigits, emailNorm, whatsTrim, string(role), now, id,
		)
	}
	if execErr != nil {
		errMsg := strings.ToLower(execErr.Error())
		if strings.Contains(errMsg, "unique") {
			if strings.Contains(errMsg, "cpf") {
				return nil, fmt.Errorf("este CPF já está cadastrado em outra conta")
			}
			if strings.Contains(errMsg, "email") {
				return nil, fmt.Errorf("este e-mail já está em uso por outra conta")
			}
			return nil, fmt.Errorf("CPF ou e-mail já cadastrado em outra conta")
		}
		return nil, fmt.Errorf("failed to admin update user: %w", execErr)
	}

	return r.GetUserByID(ctx, id)
}

// ============================================================================
// Fase 5 — CMS da Landing Page (História do Samuel)
// ============================================================================

func (r *SQLiteRepository) ListAllLandingBlocks(ctx context.Context) ([]raffle.LandingBlock, error) {
	query := `
	SELECT id, type, title, content, display_order, active, updated_at
	FROM landing_blocks
	ORDER BY display_order ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all landing blocks: %w", err)
	}
	defer rows.Close()

	blocks := make([]raffle.LandingBlock, 0)
	for rows.Next() {
		var b raffle.LandingBlock
		if err := rows.Scan(&b.ID, &b.Type, &b.Title, &b.Content, &b.DisplayOrder, &b.Active, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan landing block: %w", err)
		}
		blocks = append(blocks, b)
	}
	return blocks, nil
}

func (r *SQLiteRepository) getLandingBlockByID(ctx context.Context, id string) (*raffle.LandingBlock, error) {
	var b raffle.LandingBlock
	err := r.db.QueryRowContext(ctx, `
		SELECT id, type, title, content, display_order, active, updated_at
		FROM landing_blocks WHERE id = ?`, id).
		Scan(&b.ID, &b.Type, &b.Title, &b.Content, &b.DisplayOrder, &b.Active, &b.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

func (r *SQLiteRepository) CreateLandingBlock(ctx context.Context, block raffle.LandingBlock) (*raffle.LandingBlock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	block.Type = strings.ToLower(strings.TrimSpace(block.Type))
	block.Title = strings.TrimSpace(block.Title)
	block.Content = strings.TrimSpace(block.Content)
	if block.Type != "text" && block.Type != "image" && block.Type != "video" {
		return nil, fmt.Errorf("%w: tipo de bloco inválido (use text, image ou video)", raffle.ErrInvalidOrderInput)
	}
	if block.Content == "" {
		return nil, fmt.Errorf("%w: o conteúdo do bloco é obrigatório", raffle.ErrInvalidOrderInput)
	}
	if block.ID == "" {
		block.ID = "block-" + uuid.NewString()[:8]
	}
	if block.DisplayOrder <= 0 {
		var maxOrder sql.NullInt64
		_ = r.db.QueryRowContext(ctx, `SELECT MAX(display_order) FROM landing_blocks`).Scan(&maxOrder)
		block.DisplayOrder = int(maxOrder.Int64) + 1
	}
	block.UpdatedAt = time.Now().UTC().Truncate(time.Second)

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO landing_blocks (id, type, title, content, display_order, active, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		block.ID, block.Type, block.Title, block.Content, block.DisplayOrder, block.Active, block.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create landing block: %w", err)
	}
	return r.getLandingBlockByID(ctx, block.ID)
}

func (r *SQLiteRepository) UpdateLandingBlock(ctx context.Context, block raffle.LandingBlock) (*raffle.LandingBlock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, err := r.getLandingBlockByID(ctx, block.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, raffle.ErrLandingBlockNotFound
	}

	bType := strings.ToLower(strings.TrimSpace(block.Type))
	if bType == "" {
		bType = existing.Type
	}
	if bType != "text" && bType != "image" && bType != "video" {
		return nil, fmt.Errorf("%w: tipo de bloco inválido", raffle.ErrInvalidOrderInput)
	}
	content := strings.TrimSpace(block.Content)
	if content == "" {
		return nil, fmt.Errorf("%w: o conteúdo do bloco é obrigatório", raffle.ErrInvalidOrderInput)
	}
	order := block.DisplayOrder
	if order <= 0 {
		order = existing.DisplayOrder
	}
	now := time.Now().UTC().Truncate(time.Second)

	_, err = r.db.ExecContext(ctx, `
		UPDATE landing_blocks
		SET type = ?, title = ?, content = ?, display_order = ?, active = ?, updated_at = ?
		WHERE id = ?`,
		bType, strings.TrimSpace(block.Title), content, order, block.Active, now, block.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update landing block: %w", err)
	}
	return r.getLandingBlockByID(ctx, block.ID)
}

func (r *SQLiteRepository) DeleteLandingBlock(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	res, err := r.db.ExecContext(ctx, `DELETE FROM landing_blocks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete landing block: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return raffle.ErrLandingBlockNotFound
	}
	return nil
}

func (r *SQLiteRepository) ReorderLandingBlocks(ctx context.Context, orderedIDs []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(orderedIDs) == 0 {
		return fmt.Errorf("%w: lista de blocos vazia", raffle.ErrInvalidOrderInput)
	}

	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UTC().Truncate(time.Second)
	for idx, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE landing_blocks SET display_order = ?, updated_at = ? WHERE id = ?`, idx+1, now, id); err != nil {
			return fmt.Errorf("failed to reorder landing block %s: %w", id, err)
		}
	}
	return tx.Commit()
}

// ============================================================================
// Fase 6 — Automação WhatsApp (Status e Reenvio de Comprovantes)
// ============================================================================

func (r *SQLiteRepository) UpdateReceiptWhatsAppStatus(ctx context.Context, receiptID, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, err := r.db.ExecContext(ctx, `UPDATE receipts SET whatsapp_status = ? WHERE id = ?`, status, receiptID)
	return err
}

func (r *SQLiteRepository) GetReceiptByID(ctx context.Context, receiptID string) (*raffle.Receipt, error) {
	rc, err := scanEnrichedReceipt(r.db.QueryRowContext(ctx, `
		SELECT rc.id, rc.ticket_id, rc.raffle_id, rc.order_id, rc.user_id,
		       rc.number, rc.auth_hash, rc.whatsapp_status, rc.issued_at,
		       rf.title, u.name, u.cpf, u.email, u.whatsapp
		FROM receipts rc
		LEFT JOIN raffles rf ON rc.raffle_id = rf.id
		LEFT JOIN users u ON rc.user_id = u.id
		WHERE rc.id = ? LIMIT 1`, receiptID))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rc, nil
}

func (r *SQLiteRepository) ListRecentReceipts(ctx context.Context, limit int) ([]raffle.Receipt, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT rc.id, rc.ticket_id, rc.raffle_id, rc.order_id, rc.user_id,
		       rc.number, rc.auth_hash, rc.whatsapp_status, rc.issued_at,
		       rf.title, u.name, u.cpf, u.email, u.whatsapp
		FROM receipts rc
		LEFT JOIN raffles rf ON rc.raffle_id = rf.id
		LEFT JOIN users u ON rc.user_id = u.id
		ORDER BY rc.issued_at DESC, rc.number ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list recent receipts: %w", err)
	}
	defer rows.Close()

	result := make([]raffle.Receipt, 0)
	for rows.Next() {
		rc, err := scanEnrichedReceipt(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *rc)
	}
	return result, nil
}
