package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"sorteio_samuel/internal/raffle"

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
