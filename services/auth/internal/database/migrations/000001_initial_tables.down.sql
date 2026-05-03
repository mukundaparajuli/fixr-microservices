-- Drop Indexes
    DROP INDEX IF EXISTS idx_users_email;
    DROP INDEX IF EXISTS idx_users_phone_number;
    DROP INDEX IF EXISTS idx_refresh_tokens_user_id;
    DROP INDEX IF EXISTS idx_refresh_tokens_token_hash;
    DROP INDEX IF EXISTS idx_auth_tokens_user_id;
    DROP INDEX IF EXISTS idx_auth_tokens_token_hash;
    DROP INDEX IF EXISTS idx_auth_tokens_user_type;
    DROP INDEX IF EXISTS idx_refresh_tokens_active_user;

-- Drop Tables
    DROP TABLE IF EXISTS auth_tokens;
    DROP TABLE IF EXISTS refresh_tokens;
    DROP TABLE IF EXISTS users;

-- Drop ENUM type
    DROP TYPE IF EXISTS auth_token_type;

-- Drop Extensions 
    DROP EXTENSION IF EXISTS "pgcrypto";
    DROP EXTENSION IF EXISTS "postgis";