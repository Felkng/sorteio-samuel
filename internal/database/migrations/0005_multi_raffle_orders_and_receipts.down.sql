DELETE FROM raffles WHERE id = 'raffle-samuel-02';

DROP INDEX IF EXISTS idx_receipts_order_id;
DROP INDEX IF EXISTS idx_receipts_user_id;
DROP INDEX IF EXISTS idx_receipts_auth_hash;
DROP TABLE IF EXISTS receipts;

DROP INDEX IF EXISTS idx_raffle_tickets_user;
DROP INDEX IF EXISTS idx_raffle_tickets_order;
DROP INDEX IF EXISTS idx_raffle_tickets_raffle;
DROP TABLE IF EXISTS raffle_tickets;

DROP INDEX IF EXISTS idx_orders_status_expires;
DROP INDEX IF EXISTS idx_orders_mp_payment_id;
DROP INDEX IF EXISTS idx_orders_user_id;
DROP INDEX IF EXISTS idx_orders_raffle_id;
DROP TABLE IF EXISTS orders;
