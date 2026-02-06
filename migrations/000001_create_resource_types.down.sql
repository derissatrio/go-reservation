-- Drop trigger
DROP TRIGGER IF EXISTS update_resource_types_updated_at ON resource_types;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop index
DROP INDEX IF EXISTS idx_resource_types_active;

-- Drop table
DROP TABLE IF EXISTS resource_types;
