package repository

import (
	"context"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
)

type NodeTagRepository interface {
	Create(ctx context.Context, tag *domain.NodeTag) error
	GetAll(ctx context.Context) ([]*domain.NodeTag, error)
	FindByNode(ctx context.Context, nodeID uuid.UUID) ([]*domain.NodeTag, error)
	FindByTag(ctx context.Context, tag string) ([]*domain.NodeTag, error)
	Delete(ctx context.Context, nodeID uuid.UUID, tag string) error
	DeleteAll(ctx context.Context, nodeID uuid.UUID) error
}
