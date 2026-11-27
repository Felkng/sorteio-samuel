CREATE TABLE IF NOT EXISTS landing_blocks (
	id VARCHAR(64) PRIMARY KEY,
	type VARCHAR(20) NOT NULL, -- 'text' | 'image' | 'video'
	title VARCHAR(255) NOT NULL DEFAULT '',
	content TEXT NOT NULL,
	display_order INTEGER NOT NULL DEFAULT 0,
	active BOOLEAN NOT NULL DEFAULT 1,
	updated_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_landing_active_order ON landing_blocks(active, display_order);

CREATE TABLE IF NOT EXISTS raffles (
	id VARCHAR(64) PRIMARY KEY,
	title VARCHAR(255) NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	cover_image_url TEXT NOT NULL DEFAULT '',
	ticket_price DECIMAL(10,2) NOT NULL DEFAULT 1.00,
	range_mode VARCHAR(20) NOT NULL DEFAULT 'fixed', -- 'fixed' | 'unlimited'
	range_start INTEGER NOT NULL DEFAULT 1,
	range_end INTEGER NULL,
	last_allocated_number INTEGER NOT NULL DEFAULT 0,
	status VARCHAR(20) NOT NULL DEFAULT 'draft', -- 'draft' | 'active' | 'closed' | 'drawn'
	starts_at TIMESTAMP NULL,
	ends_at TIMESTAMP NULL,
	winner_number INTEGER NULL,
	draw_method VARCHAR(30) NULL, -- 'system_random' | 'physical_external'
	draw_notes TEXT NOT NULL DEFAULT '',
	drawn_at TIMESTAMP NULL,
	metadata_json TEXT NOT NULL DEFAULT '{}',
	created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_raffles_status_created ON raffles(status, created_at);

-- Seed inicial da história do Samuel (mídias via links externos, editável pelo Admin na Fase 5)
INSERT OR IGNORE INTO landing_blocks (id, type, title, content, display_order, active, updated_at) VALUES
(
	'landing-welcome-text',
	'text',
	'A História do Samuel',
	'Bem-vindo à campanha solidária do Samuel! Cada rifa adquirida ajuda diretamente nos cuidados, tratamentos e projetos especiais do Samuel. Participe dos nossos sorteios transparentes com confirmação instantânea via PIX.',
	1,
	1,
	'2026-11-27T00:00:00Z'
),
(
	'landing-welcome-image',
	'image',
	'Juntos pelo Samuel',
	'https://images.unsplash.com/photo-1513151233558-d860c5398176?auto=format&fit=crop&w=1200&q=80',
	2,
	1,
	'2026-11-27T00:00:00Z'
),
(
	'landing-welcome-video',
	'video',
	'Conheça nossa causa em vídeo',
	'https://www.youtube.com/watch?v=aqz-KE-bpKQ',
	3,
	1,
	'2026-11-27T00:00:00Z'
);

-- Seed inicial de sorteios (1 ativo conectado à grade 1-100 da POC + 1 encerrado para demonstração)
INSERT OR IGNORE INTO raffles (
	id, title, description, cover_image_url, ticket_price, range_mode, range_start, range_end,
	last_allocated_number, status, starts_at, ends_at, winner_number, draw_method, draw_notes, drawn_at, metadata_json, created_at
) VALUES
(
	'raffle-samuel-01',
	'1º Sorteio Solidário do Samuel',
	'Escolha seu número da sorte entre 1 e 100 por apenas R$ 1,00 e concorra ao prêmio especial desta edição!',
	'https://images.unsplash.com/photo-1513885535751-8b9238bd345a?auto=format&fit=crop&w=900&q=80',
	1.00,
	'fixed',
	1,
	100,
	0,
	'active',
	'2026-11-20T00:00:00Z',
	'2026-12-31T23:59:59Z',
	NULL,
	NULL,
	'',
	NULL,
	'{}',
	'2026-11-20T00:00:00Z'
),
(
	'raffle-samuel-00',
	'Edição Piloto — Sorteio Inaugural',
	'Sorteio inaugural já encerrado e apurado com sucesso. Obrigado a todos os participantes!',
	'https://images.unsplash.com/photo-1531058020387-3be344556be6?auto=format&fit=crop&w=900&q=80',
	1.00,
	'fixed',
	1,
	100,
	0,
	'drawn',
	'2026-10-01T00:00:00Z',
	'2026-10-31T23:59:59Z',
	42,
	'system_random',
	'Sorteio auditado eletronicamente.',
	'2026-11-01T15:00:00Z',
	'{}',
	'2026-10-01T00:00:00Z'
);
