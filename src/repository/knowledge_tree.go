package repository

import (
	"context"
	"jakegodsall/knowledge-graph/src/domain"

	"github.com/google/uuid"
)

type KnowledgeTreeRepository interface {
	GetAll(ctx context.Context) ([]*domain.KnowledgeTree, error)
	Create(ctx context.Context, tree *domain.KnowledgeTree) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.KnowledgeTree, error)
	FindByName(ctx context.Context, name string) (*domain.KnowledgeTree, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
