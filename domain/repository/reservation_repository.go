package repository

import (
	"context"

	"github.com/google/uuid"
	"reservation/domain/entity"
	"reservation/domain/valueobject"
)

type ReservationRepository interface {
	Create(ctx context.Context, reservation *entity.Reservation) error

	GetByID(ctx context.Context, id uuid.UUID) (*entity.Reservation, error)

	Update(ctx context.Context, reservation *entity.Reservation) error

	CheckAvailability(ctx context.Context, resourceTypeID int, date valueobject.ReservationDate, time valueobject.ReservationTime) (bool, error)
}
