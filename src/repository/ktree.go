package repository

import (
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
)

type KTreeRepository interface {
	GetAll() ([]*domain.KTree, error)
	GetAllSorted() ([]*domain.KTree, error)
	Create(tree *domain.KTree) error
	FindByID(id uuid.UUID) (*domain.KTree, error)
	FindByName(name string) (*domain.KTree, error)
	Rename(id uuid.UUID, name string) error
	// DeleteByID deletes the tree. The SQLite implementation also deletes the
	// tree's nodes.
	DeleteByID(id uuid.UUID) error
}
