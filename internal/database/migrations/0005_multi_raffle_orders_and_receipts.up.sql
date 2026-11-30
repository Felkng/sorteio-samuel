CREATE TABLE IF NOT EXISTS orders (
	id VARCHAR(64) PRIMARY KEY,
	raffle_id VARCHAR(64) NOT NULL,
	user_id VARCHAR(64) NOT NULL,
	total_amount DECIMAL(10,2) NOT NULL,
	quantity INTEGER NOT NULL,
	origin VARCHAR(30) NOT NULL DEFAULT 'online_pix', -- 'online_pix' | 'physical_manual'
	mp_payment_id VARCHAR(100) NULL,
	qr_code TEXT NULL,
	qr_code_base64 TEXT NULL,
	ticket_url TEXT NULL,
	status VARCHAR(20) NOT NULL DEFAULT 'pending', -- 'pending' | 'paid' | 'expired' | 'cancelled'
	created_at TIMESTAMP NOT NULL,
	expires_at TIMESTAMP NOT NULL,
	paid_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_orders_raffle_id ON orders(raffle_id);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_mp_payment_id ON orders(mp_payment_id);
CREATE INDEX IF NOT EXISTS idx_orders_status_expires ON orders(status, expires_at);

CREATE TABLE IF NOT EXISTS raffle_tickets (
	id VARCHAR(64) PRIMARY KEY,
	raffle_id VARCHAR(64) NOT NULL,
	number INTEGER NOT NULL,
	order_id VARCHAR(64) NOT NULL,
	user_id VARCHAR(64) NOT NULL,
	status VARCHAR(20) NOT NULL DEFAULT 'pending', -- 'pending' | 'paid'
	updated_at TIMESTAMP NOT NULL,
	UNIQUE(raffle_id, number)
);

CREATE INDEX IF NOT EXISTS idx_raffle_tickets_raffle ON raffle_tickets(raffle_id);
CREATE INDEX IF NOT EXISTS idx_raffle_tickets_order ON raffle_tickets(order_id);
CREATE INDEX IF NOT EXISTS idx_raffle_tickets_user ON raffle_tickets(user_id);

CREATE TABLE IF NOT EXISTS receipts (
	id VARCHAR(64) PRIMARY KEY,
	ticket_id VARCHAR(64) NOT NULL UNIQUE,
	raffle_id VARCHAR(64) NOT NULL,
	order_id VARCHAR(64) NOT NULL,
	user_id VARCHAR(64) NOT NULL,
	number INTEGER NOT NULL,
	auth_hash VARCHAR(128) NOT NULL UNIQUE,
	whatsapp_status VARCHAR(20) NOT NULL DEFAULT 'not_sent', -- 'not_sent' | 'sent' | 'failed'
	issued_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_receipts_auth_hash ON receipts(auth_hash);
CREATE INDEX IF NOT EXISTS idx_receipts_user_id ON receipts(user_id);
CREATE INDEX IF NOT EXISTS idx_receipts_order_id ON receipts(order_id);

-- Seed idempotente de 1 sorteio ativo em modo Faixa Ilimitada (unlimited) para validação das duas modalidades
INSERT OR IGNORE INTO raffles (
	id, title, description, cover_image_url, ticket_price, range_mode, range_start, range_end,
	last_allocated_number, status, starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at, metadata_json, created_at
) VALUES (
	'raffle-samuel-02',
	'2º Sorteio Solidário — Cotas Ilimitadas',
	'Escolha quantas cotas quiser por R$ 1,00 cada! Seus números da sorte são gerados automaticamente e exclusivos no ato da reserva.',
	'https://images.unsplash.com/photo-1513151233558-d860c5398176?auto=format&fit=crop&w=900&q=80',
	1.00,
	'unlimited',
	1,
	NULL,
	0,
	'active',
	'2026-11-30T00:00:00Z',
	'2026-12-31T23:59:59Z',
	NULL,
	NULL,
	'',
	NULL,
	'{}',
	'2026-11-30T00:00:00Z'
);
