package entity

import (
	"time"

	"reservation/domain/enum"
	"reservation/domain/valueobject"
)

type Reservation struct {
	ID              valueobject.ID
	UserID          valueobject.ID
	ResourceTypeID  valueobject.ResourceTypeID
	ReservationDate valueobject.ReservationDate
	ReservationTime valueobject.ReservationTime
	Status          enum.ReservationStatus
	CustomerNotes   string
	Version         int
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewReservation(
	userID valueobject.ID,
	resourceTypeID valueobject.ResourceTypeID,
	reservationDate valueobject.ReservationDate,
	reservationTime valueobject.ReservationTime,
	customerNotes string,
) (*Reservation, error) {
	now := time.Now()

	return &Reservation{
		ID:              valueobject.NewID(),
		UserID:          userID,
		ResourceTypeID:  resourceTypeID,
		ReservationDate: reservationDate,
		ReservationTime: reservationTime,
		Status:          enum.StatusPending,
		CustomerNotes:   customerNotes,
		Version:         0,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

func ReconstructReservation(
	id string,
	userID valueobject.ID,
	resourceTypeID valueobject.ResourceTypeID,
	reservationDate valueobject.ReservationDate,
	reservationTime valueobject.ReservationTime,
	status enum.ReservationStatus,
	customerNotes string,
	version int,
	createdAt time.Time,
	updatedAt time.Time,
) (*Reservation, error) {
	entityID, err := valueobject.ParseID(id)
	if err != nil {
		return nil, err
	}

	return &Reservation{
		ID:              entityID,
		UserID:          userID,
		ResourceTypeID:  resourceTypeID,
		ReservationDate: reservationDate,
		ReservationTime: reservationTime,
		Status:          status,
		CustomerNotes:   customerNotes,
		Version:         version,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}, nil
}

func (r *Reservation) IncrementVersion() {
	r.Version++
}
