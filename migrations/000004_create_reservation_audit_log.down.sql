-- Drop indexes
DROP INDEX IF EXISTS idx_audit_log_user;
DROP INDEX IF EXISTS idx_audit_log_reservation;

-- Drop table
DROP TABLE IF EXISTS reservation_audit_log;
