CREATE TABLE IF NOT EXISTS tickets (
	number INTEGER PRIMARY KEY,
	status VARCHAR(20) NOT NULL DEFAULT 'available',
	current_reservation_id VARCHAR(64) NULL,
	updated_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS ticket_reservations (
	id VARCHAR(64) PRIMARY KEY,
	number INTEGER NOT NULL,
	buyer_email VARCHAR(255) NOT NULL,
	buyer_whatsapp VARCHAR(30) NOT NULL,
	amount DECIMAL(10,2) NOT NULL,
	transaction_id VARCHAR(100) NULL,
	external_reference VARCHAR(100) NOT NULL,
	qr_code TEXT NULL,
	qr_code_base64 TEXT NULL,
	ticket_url TEXT NULL,
	status VARCHAR(20) NOT NULL,
	created_at TIMESTAMP NOT NULL,
	expires_at TIMESTAMP NOT NULL,
	paid_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_res_number ON ticket_reservations(number);
CREATE INDEX IF NOT EXISTS idx_res_txid ON ticket_reservations(transaction_id);
CREATE INDEX IF NOT EXISTS idx_res_extref ON ticket_reservations(external_reference);
CREATE INDEX IF NOT EXISTS idx_res_status_expires ON ticket_reservations(status, expires_at);
