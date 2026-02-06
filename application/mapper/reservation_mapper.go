package mapper

import (
	"time"

	"reservation/application/dto"
	"reservation/domain/entity"
)

type ReservationMapper struct{}

func NewReservationMapper() *ReservationMapper {
	return &ReservationMapper{}
}

func (m *ReservationMapper) ToDTO(reservation *entity.Reservation) *dto.ReservationResponse {
	return &dto.ReservationResponse{
		ID:              reservation.ID.String(),
		UserID:          reservation.UserID.String(),
		ResourceTypeID:  reservation.ResourceTypeID.Int(),
		ReservationDate: reservation.ReservationDate.String(),
		ReservationTime: reservation.ReservationTime.String(),
		Status:          reservation.Status.String(),
		CustomerNotes:   reservation.CustomerNotes,
		CreatedAt:       reservation.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       reservation.UpdatedAt.Format(time.RFC3339),
	}
}
