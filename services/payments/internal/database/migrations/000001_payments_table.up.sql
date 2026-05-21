BEGIN;

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Create enum types
CREATE TYPE tx_direction AS ENUM ('in', 'out');
CREATE TYPE tx_type AS ENUM ('topup', 'payment', 'refund', 'payout');
CREATE TYPE topup_status AS ENUM ('pending', 'completed', 'failed');
CREATE TYPE job_payment_status AS ENUM ('pending', 'held', 'completed', 'refunded');
CREATE TYPE payout_status AS ENUM ('pending', 'processing', 'completed', 'failed');

-- Create tables
CREATE TABLE bolt_exchange_rates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    npr_per_bolt DECIMAL(10, 4) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE wallets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE,
    bolts_balance DECIMAL(15, 2) NOT NULL DEFAULT 0,
    is_frozen BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE bolt_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    type tx_type NOT NULL,
    direction tx_direction NOT NULL,
    amount DECIMAL(15, 2) NOT NULL,
    reference_id UUID,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE topup_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    npr_amount DECIMAL(12, 2) NOT NULL,
    bolts_created DECIMAL(15, 2) NOT NULL,
    gateway VARCHAR(50) NOT NULL,
    gateway_txn_id VARCHAR(255),
    status topup_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE job_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL UNIQUE,
    requester_wallet UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    fixr_wallet UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    bolts_amount DECIMAL(15, 2) NOT NULL,
    status job_payment_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE payout_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    bolts_requested DECIMAL(15, 2) NOT NULL,
    npr_amount DECIMAL(12, 2) NOT NULL,
    bank_account VARCHAR(255) NOT NULL,
    status payout_status NOT NULL DEFAULT 'pending',
    failure_reason VARCHAR(500),
    processed_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX idx_wallets_user_id ON wallets(user_id);
CREATE INDEX idx_bolt_txns_wallet_id ON bolt_transactions(wallet_id);
CREATE INDEX idx_bolt_txns_reference_id ON bolt_transactions(reference_id);
CREATE INDEX idx_bolt_txns_type ON bolt_transactions(type);
CREATE INDEX idx_bolt_txns_created_at ON bolt_transactions(created_at);
CREATE INDEX idx_topup_wallet_id ON topup_transactions(wallet_id);
CREATE INDEX idx_topup_status ON topup_transactions(status);
CREATE INDEX idx_topup_gateway_txn_id ON topup_transactions(gateway_txn_id);
CREATE INDEX idx_job_payments_request_id ON job_payments(request_id);
CREATE INDEX idx_job_payments_requester_wallet ON job_payments(requester_wallet);
CREATE INDEX idx_job_payments_fixr_wallet ON job_payments(fixr_wallet);
CREATE INDEX idx_job_payments_status ON job_payments(status);
CREATE INDEX idx_payout_wallet_id ON payout_requests(wallet_id);
CREATE INDEX idx_payout_status ON payout_requests(status);

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers
CREATE TRIGGER trg_wallets_updated_at
BEFORE UPDATE ON wallets
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_topup_updated_at
BEFORE UPDATE ON topup_transactions
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_job_payments_updated_at
BEFORE UPDATE ON job_payments
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_payout_updated_at
BEFORE UPDATE ON payout_requests
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

COMMIT;