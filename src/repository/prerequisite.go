package repository

import (
	"context"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
)

type PrerequisiteRepository interface {
	Create(ctx context.Context, prerequisite *domain.Prerequisite) error
	GetAll(ctx context.Context) ([]*domain.Prerequisite, error)
	// FindByNode returns the prerequisites the node requires.
	FindByNode(ctx context.Context, nodeID uuid.UUID) ([]*domain.Prerequisite, error)
	// FindDependents returns the prerequisites that require the node.
	FindDependents(ctx context.Context, nodeID uuid.UUID) ([]*domain.Prerequisite, error)
	DeleteByID(ctx context.Context, nodeID uuid.UUID, requiresNodeID uuid.UUID) error
}
