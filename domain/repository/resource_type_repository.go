package repository

import (
	"context"

	"reservation/domain/entity"
)

type ResourceTypeRepository interface {
	GetActiveByID(ctx context.Context, id int) (*entity.ResourceType, error)

	List(ctx context.Context) ([]*entity.ResourceType, error)
}
