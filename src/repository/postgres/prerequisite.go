package postgres

import (
	"context"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type PrerequisiteRepository struct {
	conn *pgx.Conn
}

func NewPrerequisiteRepository(conn *pgx.Conn) *PrerequisiteRepository {
	return &PrerequisiteRepository{conn: conn}
}

func (r *PrerequisiteRepository) Create(ctx context.Context, prerequisite *domain.Prerequisite) error {
	return nil
}

func (r *PrerequisiteRepository) GetAll(ctx context.Context) ([]*domain.Prerequisite, error) {
	return nil, nil
}

func (r *PrerequisiteRepository) FindByNode(ctx context.Context, nodeID uuid.UUID) ([]*domain.Prerequisite, error) {
	return nil, nil
}

func (r *PrerequisiteRepository) FindDependents(ctx context.Context, nodeID uuid.UUID) ([]*domain.Prerequisite, error) {
	return nil, nil
}

func (r *PrerequisiteRepository) DeleteByID(ctx context.Context, nodeID uuid.UUID, requiresNodeID uuid.UUID) error {
	return nil
}
