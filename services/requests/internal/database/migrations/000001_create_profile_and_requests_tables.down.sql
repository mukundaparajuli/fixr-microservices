BEGIN;

-- Drop triggers first
DROP TRIGGER IF EXISTS trg_service_categories_updated_at ON service_categories;
DROP TRIGGER IF EXISTS trg_vehicles_updated_at ON vehicles;
DROP TRIGGER IF EXISTS trg_requests_updated_at ON requests;
DROP TRIGGER IF EXISTS trg_categories_updated_at ON categories;
DROP TRIGGER IF EXISTS trg_fixr_profiles_updated_at ON fixr_profiles;
DROP TRIGGER IF EXISTS trg_user_profiles_updated_at ON user_profiles;

-- Drop function
DROP FUNCTION IF EXISTS set_updated_at() CASCADE;

-- Drop indexes
DROP INDEX IF EXISTS idx_service_categories_name;
DROP INDEX IF EXISTS idx_categories_name;
DROP INDEX IF EXISTS idx_vehicles_user_id;
DROP INDEX IF EXISTS idx_fixr_profiles_location;
DROP INDEX IF EXISTS idx_requests_location;
DROP INDEX IF EXISTS idx_requests_fixer_id;
DROP INDEX IF EXISTS idx_requests_requester_id;
DROP INDEX IF EXISTS idx_requests_status;
DROP INDEX IF EXISTS idx_fixr_profiles_phone_number;
DROP INDEX IF EXISTS idx_fixr_profiles_email;
DROP INDEX IF EXISTS idx_user_profiles_phone_number;
DROP INDEX IF EXISTS idx_user_profiles_email;
DROP INDEX IF EXISTS idx_requests_category;

-- Drop tables (child tables first is still good practice)
DROP TABLE IF EXISTS service_categories;
DROP TABLE IF EXISTS vehicles;
DROP TABLE IF EXISTS requests;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS fixr_profiles;
DROP TABLE IF EXISTS user_profiles;

-- Drop enum type
DROP TYPE IF EXISTS request_status CASCADE;

-- Drop extensions (ONLY safe in isolated dev DB)
DROP EXTENSION IF EXISTS postgis CASCADE;
DROP EXTENSION IF EXISTS "pgcrypto" CASCADE;

COMMIT;