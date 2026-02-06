-- Create resource_types table
CREATE TABLE resource_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    business_hours_start TIME NOT NULL DEFAULT '09:00',
    business_hours_end TIME NOT NULL DEFAULT '17:00',
    cancellation_deadline_hours INT NOT NULL DEFAULT 24,
    modification_deadline_hours INT NOT NULL DEFAULT 24,
    slot_duration_minutes INT NOT NULL DEFAULT 60,
    metadata_schema JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT business_hours_valid CHECK (business_hours_end > business_hours_start),
    CONSTRAINT cancellation_deadline_valid CHECK (cancellation_deadline_hours >= 0),
    CONSTRAINT modification_deadline_valid CHECK (modification_deadline_hours >= 0),
    CONSTRAINT slot_duration_valid CHECK (slot_duration_minutes > 0)
);

-- Create index for active resource types
CREATE INDEX idx_resource_types_active ON resource_types (id) WHERE is_active = TRUE;

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_resource_types_updated_at
    BEFORE UPDATE ON resource_types
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Insert default resource type (example)
INSERT INTO resource_types (name, business_hours_start, business_hours_end, slot_duration_minutes)
VALUES ('Default Resource', '09:00', '17:00', 60);
