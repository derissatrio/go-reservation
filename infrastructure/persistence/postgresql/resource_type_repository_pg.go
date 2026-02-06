package postgresql

import (
	"context"
	"strings"

	"reservation/domain/entity"
	"reservation/domain/repository"
	"reservation/infrastructure/persistence/models"
	"gorm.io/gorm"
)

type resourceTypeRepositoryPG struct {
	db *gorm.DB
}

func NewResourceTypeRepositoryPG(db *gorm.DB) repository.ResourceTypeRepository {
	return &resourceTypeRepositoryPG{db: db}
}

func (r *resourceTypeRepositoryPG) GetActiveByID(ctx context.Context, id int) (*entity.ResourceType, error) {
	var model models.ResourceType

	if err := r.db.WithContext(ctx).
		Where("id = ? AND is_active = ?", id, true).
		First(&model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return r.toDomain(&model)
}

func (r *resourceTypeRepositoryPG) List(ctx context.Context) ([]*entity.ResourceType, error) {
	var models []models.ResourceType

	if err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("name ASC").
		Find(&models).Error; err != nil {
		return nil, err
	}

	resourceTypes := make([]*entity.ResourceType, 0, len(models))
	for _, model := range models {
		domain, err := r.toDomain(&model)
		if err != nil {
			return nil, err
		}
		resourceTypes = append(resourceTypes, domain)
	}

	return resourceTypes, nil
}

func (r *resourceTypeRepositoryPG) toDomain(model *models.ResourceType) (*entity.ResourceType, error) {
	// Parse time strings from "HH:MM:SS" format to "HH:MM"
	startTime := strings.TrimSuffix(model.BusinessHoursStart, ":00")
	endTime := strings.TrimSuffix(model.BusinessHoursEnd, ":00")

	return entity.ReconstructResourceType(
		model.ID,
		model.Name,
		startTime,
		endTime,
		model.CancellationDeadlineHours,
		model.ModificationDeadlineHours,
		model.SlotDurationMinutes,
		model.IsActive,
	)
}
