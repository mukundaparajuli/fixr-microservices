BEGIN;

-- Drop triggers
DROP TRIGGER IF EXISTS trg_payout_updated_at ON payout_requests;
DROP TRIGGER IF EXISTS trg_job_payments_updated_at ON job_payments;
DROP TRIGGER IF EXISTS trg_topup_updated_at ON topup_transactions;
DROP TRIGGER IF EXISTS trg_wallets_updated_at ON wallets;

-- Drop function
DROP FUNCTION IF EXISTS set_updated_at() CASCADE;

-- Drop indexes
DROP INDEX IF EXISTS idx_payout_wallet_id;
DROP INDEX IF EXISTS idx_payout_status;
DROP INDEX IF EXISTS idx_job_payments_status;
DROP INDEX IF EXISTS idx_job_payments_fixr_wallet;
DROP INDEX IF EXISTS idx_job_payments_requester_wallet;
DROP INDEX IF EXISTS idx_job_payments_request_id;
DROP INDEX IF EXISTS idx_topup_gateway_txn_id;
DROP INDEX IF EXISTS idx_topup_status;
DROP INDEX IF EXISTS idx_topup_wallet_id;
DROP INDEX IF EXISTS idx_bolt_txns_created_at;
DROP INDEX IF EXISTS idx_bolt_txns_type;
DROP INDEX IF EXISTS idx_bolt_txns_reference_id;
DROP INDEX IF EXISTS idx_bolt_txns_wallet_id;
DROP INDEX IF EXISTS idx_wallets_user_id;

-- Drop tables (most dependent first)
DROP TABLE IF EXISTS payout_requests;
DROP TABLE IF EXISTS job_payments;
DROP TABLE IF EXISTS topup_transactions;
DROP TABLE IF EXISTS bolt_transactions;
DROP TABLE IF EXISTS wallets;
DROP TABLE IF EXISTS bolt_exchange_rates;

-- Drop enum types
DROP TYPE IF EXISTS payout_status;
DROP TYPE IF EXISTS job_payment_status;
DROP TYPE IF EXISTS topup_status;
DROP TYPE IF EXISTS tx_type;
DROP TYPE IF EXISTS tx_direction;

-- Drop extensions
DROP EXTENSION IF EXISTS "pgcrypto" CASCADE;

COMMIT;