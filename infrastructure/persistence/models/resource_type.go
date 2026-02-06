package models

import (
	"time"
)

// ResourceType represents the resource_types table in the database
type ResourceType struct {
	ID                           int        `gorm:"primaryKey;auto_increment" json:"id"`
	Name                         string     `gorm:"type:varchar(255);not null;unique" json:"name"`
	BusinessHoursStart           string     `gorm:"type:time;not null;default:'09:00:00'" json:"business_hours_start"`
	BusinessHoursEnd             string     `gorm:"type:time;not null;default:'17:00:00'" json:"business_hours_end"`
	CancellationDeadlineHours    int        `gorm:"not null;default:24" json:"cancellation_deadline_hours"`
	ModificationDeadlineHours    int        `gorm:"not null;default:24" json:"modification_deadline_hours"`
	SlotDurationMinutes          int        `gorm:"not null;default:60" json:"slot_duration_minutes"`
	MetadataSchema               string     `gorm:"type:jsonb" json:"metadata_schema,omitempty"`
	IsActive                     bool       `gorm:"not null;default:true;index" json:"is_active"`
	CreatedAt                    time.Time  `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt                    time.Time  `gorm:"not null;default:now()" json:"updated_at"`

	// Relationships
	Reservations []Reservation `gorm:"foreignKey:ResourceTypeID" json:"-"`
}

// TableName specifies the table name for GORM
func (ResourceType) TableName() string {
	return "resource_types"
}
