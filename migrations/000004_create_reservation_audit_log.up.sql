-- Create reservation_audit_log table
CREATE TABLE reservation_audit_log (
    id BIGSERIAL PRIMARY KEY,
    reservation_id UUID NOT NULL,
    user_id UUID NOT NULL,
    operation VARCHAR(50) NOT NULL,
    old_status VARCHAR(20),
    new_status VARCHAR(20),
    changes JSONB,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_audit_log_reservation
        FOREIGN KEY (reservation_id) REFERENCES reservations(id) ON DELETE CASCADE
);

-- Create indexes for audit log queries
CREATE INDEX idx_audit_log_reservation
    ON reservation_audit_log(reservation_id, created_at DESC);

CREATE INDEX idx_audit_log_user
    ON reservation_audit_log(user_id, created_at DESC);
