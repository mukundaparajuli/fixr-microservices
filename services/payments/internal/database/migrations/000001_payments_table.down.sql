CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- NPR to Bolt conversion rate history
CREATE TABLE bolt_exchange_rates (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    npr_per_bolt  NUMERIC(10, 4) NOT NULL,  -- e.g. 1.00 means 1 NPR = 1 Bolt
    created_by    UUID NOT NULL,            -- admin user_id from auth MS
    effective_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- One wallet per user (user or fixr — differentiated by account_type in auth MS)
CREATE TABLE wallets (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID UNIQUE NOT NULL,     -- ref to auth MS users.id
    bolt_balance   BIGINT NOT NULL DEFAULT 0 CHECK (bolt_balance >= 0),
    is_frozen      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at     TIMESTAMP
);

-- Immutable ledger: every single bolt debit/credit goes here
-- Never update or delete rows; append only
CREATE TYPE tx_type AS ENUM ('topup', 'job_payment', 'refund', 'payout', 'adjustment');
CREATE TYPE tx_direction AS ENUM ('credit', 'debit');

CREATE TABLE bolt_transactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id),
    amount          BIGINT NOT NULL CHECK (amount > 0),  -- always positive; direction tells sign
    direction       tx_direction NOT NULL,
    type            tx_type NOT NULL,
    reference_id    UUID,                -- topup_id, job_payment_id, payout_id etc.
    balance_after   BIGINT NOT NULL,     -- denormalized snapshot for audit trails
    note            TEXT,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tracks each NPR -> Bolt top-up via payment gateway
CREATE TYPE topup_status AS ENUM ('pending', 'completed', 'failed');

CREATE TABLE topup_transactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id),
    user_id         UUID NOT NULL,
    npm_amount      NUMERIC(12, 2) NOT NULL CHECK (npm_amount > 0),  -- NPR paid
    bolts_credited  BIGINT NOT NULL,
    exchange_rate_id UUID NOT NULL REFERENCES bolt_exchange_rates(id),
    gateway         VARCHAR(50) NOT NULL,   -- 'khalti', 'esewa', 'stripe'
    gateway_txn_id  TEXT,                   -- ID returned by gateway
    status          topup_status NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Bolt transfer between user and fixr for a completed job
-- request_id and requester_id/fixr_id are owned by request MS — no FK, just stored IDs
CREATE TYPE job_payment_status AS ENUM ('held', 'released', 'refunded');

CREATE TABLE job_payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id          UUID NOT NULL,          -- from request MS
    requester_wallet_id UUID NOT NULL REFERENCES wallets(id),
    fixr_wallet_id      UUID NOT NULL REFERENCES wallets(id),
    bolt_amount         BIGINT NOT NULL CHECK (bolt_amount > 0),
    platform_fee_bolts  BIGINT NOT NULL DEFAULT 0,  
    status              job_payment_status NOT NULL DEFAULT 'held',
    held_at             TIMESTAMP,
    released_at         TIMESTAMP,
    refunded_at         TIMESTAMP,
    created_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Fixr's request to redeem Bolts back to NPR
CREATE TYPE payout_status AS ENUM ('pending', 'processing', 'completed', 'failed');

CREATE TABLE payout_requests (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id       UUID NOT NULL REFERENCES wallets(id),
    fixr_id         UUID NOT NULL,             -- from auth MS
    bolts_redeemed  BIGINT NOT NULL CHECK (bolts_redeemed > 0),
    npr_amount      NUMERIC(12, 2) NOT NULL,   -- calculated at time of request
    exchange_rate_id UUID NOT NULL REFERENCES bolt_exchange_rates(id),
    bank_details    JSONB NOT NULL DEFAULT '{}'::jsonb,  -- account number, bank name etc.
    status          payout_status NOT NULL DEFAULT 'pending',
    processed_at    TIMESTAMP,
    gateway_ref     TEXT,
    created_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Triggers for updated_at
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN 
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
 END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_wallets_updated_at
BEFORE UPDATE ON wallets FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_topup_updated_at
BEFORE UPDATE ON topup_transactions FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_job_payments_updated_at
BEFORE UPDATE ON job_payments FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TRIGGER trg_payout_updated_at
BEFORE UPDATE ON payout_requests FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Indexes
CREATE INDEX idx_wallets_user_id ON wallets(user_id);

CREATE INDEX idx_bolt_txns_wallet_id ON bolt_transactions(wallet_id);
CREATE INDEX idx_bolt_txns_reference_id ON bolt_transactions(reference_id);
CREATE INDEX idx_bolt_txns_type ON bolt_transactions(type);
CREATE INDEX idx_bolt_txns_created_at ON bolt_transactions(created_at DESC);

CREATE INDEX idx_topup_wallet_id ON topup_transactions(wallet_id);
CREATE INDEX idx_topup_status ON topup_transactions(status);
CREATE INDEX idx_topup_gateway_txn_id ON topup_transactions(gateway_txn_id);

CREATE INDEX idx_job_payments_request_id ON job_payments(request_id);
CREATE INDEX idx_job_payments_requester_wallet ON job_payments(requester_wallet_id);
CREATE INDEX idx_job_payments_fixr_wallet ON job_payments(fixr_wallet_id);
CREATE INDEX idx_job_payments_status ON job_payments(status);

CREATE INDEX idx_payout_wallet_id ON payout_requests(wallet_id);
CREATE INDEX idx_payout_status ON payout_requests(status);