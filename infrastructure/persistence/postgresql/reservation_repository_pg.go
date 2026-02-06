package postgresql

import (
	"context"

	"reservation/domain/entity"
	"reservation/domain/enum"
	"reservation/domain/repository"
	"reservation/domain/valueobject"
	"reservation/infrastructure/persistence/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type reservationRepositoryPG struct {
	db *gorm.DB
}

func NewReservationRepositoryPG(db *gorm.DB) repository.ReservationRepository {
	return &reservationRepositoryPG{db: db}
}

func (r *reservationRepositoryPG) Create(ctx context.Context, reservation *entity.Reservation) error {
	model := r.toModel(reservation)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return err
	}

	return nil
}

func (r *reservationRepositoryPG) GetByID(ctx context.Context, id uuid.UUID) (*entity.Reservation, error) {
	var model models.Reservation

	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return r.toDomain(&model)
}

func (r *reservationRepositoryPG) Update(ctx context.Context, reservation *entity.Reservation) error {
	result := r.db.WithContext(ctx).
		Model(&models.Reservation{}).
		Where("id = ? AND version = ?", reservation.ID.String(), reservation.Version).
		Updates(map[string]interface{}{
			"status":           reservation.Status.String(),
			"reservation_date": reservation.ReservationDate.Time(),
			"reservation_time": reservation.ReservationTime.Time(),
			"version":          reservation.Version + 1,
			"updated_at":       reservation.UpdatedAt,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *reservationRepositoryPG) CheckAvailability(ctx context.Context, resourceTypeID int, date valueobject.ReservationDate, time valueobject.ReservationTime) (bool, error) {
	var count int64

	err := r.db.WithContext(ctx).
		Model(&models.Reservation{}).
		Where("resource_type_id = ? AND reservation_date = ? AND reservation_time = ?",
			resourceTypeID, date.Time(), time.Time()).
		Where("status NOT IN (?)", []string{"cancelled", "completed"}).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count == 0, nil
}

func (r *reservationRepositoryPG) toModel(reservation *entity.Reservation) *models.Reservation {
	return &models.Reservation{
		ID:              reservation.ID.UUID(),
		UserID:          reservation.UserID.UUID(),
		ResourceTypeID:  reservation.ResourceTypeID.Int(),
		ReservationDate: reservation.ReservationDate.Time(),
		ReservationTime: reservation.ReservationTime.Time(),
		Status:          reservation.Status.String(),
		CustomerNotes:   reservation.CustomerNotes,
		Version:         reservation.Version,
		CreatedAt:       reservation.CreatedAt,
		UpdatedAt:       reservation.UpdatedAt,
	}
}

func (r *reservationRepositoryPG) toDomain(model *models.Reservation) (*entity.Reservation, error) {
	userID, err := valueobject.ParseID(model.UserID.String())
	if err != nil {
		return nil, err
	}

	reservationDate, err := valueobject.NewReservationDate(model.ReservationDate)
	if err != nil {
		return nil, err
	}

	reservationTime := valueobject.NewReservationTimeFromTime(model.ReservationTime)

	reservationStatus, err := enum.NewReservationStatus(model.Status)
	if err != nil {
		return nil, err
	}

	resourceTypeID, err := valueobject.NewResourceTypeID(model.ResourceTypeID)
	if err != nil {
		return nil, err
	}

	return entity.ReconstructReservation(
		model.ID.String(),
		userID,
		resourceTypeID,
		reservationDate,
		reservationTime,
		reservationStatus,
		model.CustomerNotes,
		model.Version,
		model.CreatedAt,
		model.UpdatedAt,
	)
}
