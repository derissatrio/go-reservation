-- Drop trigger
DROP TRIGGER IF EXISTS update_reservations_updated_at ON reservations;

-- Drop indexes
DROP INDEX IF EXISTS idx_reservations_user_resource_time;
DROP INDEX IF EXISTS idx_reservations_resource_time;
DROP INDEX IF EXISTS idx_reservations_date_range;
DROP INDEX IF EXISTS idx_reservations_user_status;
DROP INDEX IF EXISTS idx_reservations_user_date;

-- Drop table
DROP TABLE IF EXISTS reservations;
