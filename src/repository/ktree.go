package repository

import (
	"context"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
)

type KTreeRepository interface {
	GetAll(ctx context.Context) ([]*domain.KTree, error)
	GetAllSorted(ctx context.Context) ([]*domain.KTree, error)
	Create(ctx context.Context, tree *domain.KTree) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.KTree, error)
	FindByName(ctx context.Context, name string) (*domain.KTree, error)
	Rename(ctx context.Context, id uuid.UUID, name string) error
	// DeleteByID deletes the tree. The SQLite implementation also deletes the
	// tree's nodes.
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
