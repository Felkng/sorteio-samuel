DELETE FROM landing_blocks WHERE id IN ('landing-gallery-2', 'landing-gallery-3', 'landing-gallery-4');
UPDATE landing_blocks SET display_order = 3 WHERE id = 'landing-welcome-video';
