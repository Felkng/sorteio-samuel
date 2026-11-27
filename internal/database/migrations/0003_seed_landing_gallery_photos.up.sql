-- Seed complementar para exibir a Grade de Fotos (Photo Gallery) na Landing Page
INSERT OR IGNORE INTO landing_blocks (id, type, title, content, display_order, active, updated_at) VALUES
(
	'landing-gallery-2',
	'image',
	'Momentos de alegria',
	'https://images.unsplash.com/photo-1502086223501-7ea6ecd79368?auto=format&fit=crop&w=900&q=80',
	3,
	1,
	'2026-11-27T00:00:00Z'
),
(
	'landing-gallery-3',
	'image',
	'Carinho e esperança',
	'https://images.unsplash.com/photo-1476703993599-0035a21b17a9?auto=format&fit=crop&w=900&q=80',
	4,
	1,
	'2026-11-27T00:00:00Z'
),
(
	'landing-gallery-4',
	'image',
	'Cada gesto importa',
	'https://images.unsplash.com/photo-1519340241574-2cec6aef0c01?auto=format&fit=crop&w=900&q=80',
	5,
	1,
	'2026-11-27T00:00:00Z'
);

-- Ajusta ordem do vídeo para ficar após a grade de fotos
UPDATE landing_blocks SET display_order = 6 WHERE id = 'landing-welcome-video';
