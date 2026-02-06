package models

import (
	"time"

	"github.com/google/uuid"
)

type Reservation struct {
	ID              uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	ResourceTypeID  int        `gorm:"not null;index" json:"resource_type_id"`
	ReservationDate time.Time  `gorm:"type:date;not null;index" json:"reservation_date"`
	ReservationTime time.Time  `gorm:"type:time;not null;index" json:"reservation_time"`
	Status          string     `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`
	CustomerNotes   string     `gorm:"type:text" json:"customer_notes,omitempty"`
	Version         int        `gorm:"not null;default:0" json:"version"`
	CreatedAt       time.Time  `gorm:"not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"not null;default:now()" json:"updated_at"`

	ResourceType *ResourceType `gorm:"foreignKey:ResourceTypeID" json:"-"`
}

// TableName specifies the table name for GORM
func (Reservation) TableName() string {
	return "reservations"
}
