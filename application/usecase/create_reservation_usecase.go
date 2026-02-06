package usecase

import (
	"context"

	"reservation/application/dto"
	"reservation/application/mapper"
	"reservation/domain/entity"
	"reservation/domain/repository"
	"reservation/domain/service"
	"reservation/domain/valueobject"
	"reservation/pkg/errors"
)

type CreateReservationUseCase struct {
	reservationRepo   repository.ReservationRepository
	resourceTypeRepo  repository.ResourceTypeRepository
	reservationPolicy *service.ReservationPolicy
	mapper            *mapper.ReservationMapper
}

func NewCreateReservationUseCase(
	reservationRepo repository.ReservationRepository,
	resourceTypeRepo repository.ResourceTypeRepository,
) *CreateReservationUseCase {
	return &CreateReservationUseCase{
		reservationRepo:   reservationRepo,
		resourceTypeRepo:  resourceTypeRepo,
		reservationPolicy: service.NewReservationPolicy(),
		mapper:            mapper.NewReservationMapper(),
	}
}

func (uc *CreateReservationUseCase) Execute(ctx context.Context, auth valueobject.AuthenticatedUser, req *dto.CreateReservationRequest) (*dto.ReservationResponse, error) {
	reservationDate, err := valueobject.NewReservationDateFromString(req.ReservationDate)
	if err != nil {
		return nil, err
	}

	reservationTime, err := valueobject.NewReservationTime(req.ReservationTime)
	if err != nil {
		return nil, err
	}

	resourceType, err := uc.resourceTypeRepo.GetActiveByID(ctx, req.ResourceTypeID)
	if err != nil {
		return nil, err
	}

	if resourceType == nil {
		return nil, errors.ResourceTypeNotFound.Err()
	}

	if err := uc.reservationPolicy.ValidateBusinessHours(reservationTime, resourceType); err != nil {
		return nil, err
	}

	available, err := uc.reservationRepo.CheckAvailability(ctx, req.ResourceTypeID, reservationDate, reservationTime)
	if err != nil {
		return nil, err
	}
	if !available {
		return nil, errors.ReservationSlotUnavailable.Err()
	}

	resourceTypeID, err := valueobject.NewResourceTypeID(req.ResourceTypeID)
	if err != nil {
		return nil, err
	}

	reservation, err := entity.NewReservation(
		auth.UserID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		req.CustomerNotes,
	)
	if err != nil {
		return nil, err
	}

	if err := uc.reservationRepo.Create(ctx, reservation); err != nil {
		return nil, errors.Wrap(errors.DatabaseError, err)
	}

	return uc.mapper.ToDTO(reservation), nil
}
