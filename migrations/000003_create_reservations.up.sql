-- Create reservations table
CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    resource_type_id INT NOT NULL,
    reservation_date DATE NOT NULL,
    reservation_time TIME NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    customer_notes TEXT,
    metadata JSONB,
    version INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_reservations_resource_type
        FOREIGN KEY (resource_type_id) REFERENCES resource_types(id) ON DELETE RESTRICT,
    CONSTRAINT valid_status CHECK (status IN ('pending', 'confirmed', 'completed', 'cancelled')),
    CONSTRAINT version_non_negative CHECK (version >= 0)
);

-- Create indexes for performance
CREATE INDEX idx_reservations_user_date
    ON reservations(user_id, reservation_date, reservation_time DESC);

CREATE INDEX idx_reservations_user_status
    ON reservations(user_id, status)
    WHERE status IN ('pending', 'confirmed');

CREATE INDEX idx_reservations_date_range
    ON reservations(reservation_date, reservation_time);

CREATE INDEX idx_reservations_resource_time
    ON reservations(resource_type_id, reservation_date, reservation_time)
    WHERE status NOT IN ('cancelled', 'completed');

-- Create unique constraint to prevent duplicate reservations
CREATE UNIQUE INDEX idx_reservations_user_resource_time
    ON reservations(user_id, resource_type_id, reservation_date, reservation_time)
    WHERE status NOT IN ('cancelled', 'completed');

-- Create trigger to update updated_at timestamp
CREATE TRIGGER update_reservations_updated_at
    BEFORE UPDATE ON reservations
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
