package postgres

import (
	"context"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type NodeTagRepository struct {
	conn *pgx.Conn
}

func NewNodeTagRepository(conn *pgx.Conn) *NodeTagRepository {
	return &NodeTagRepository{conn: conn}
}

func (r *NodeTagRepository) Create(ctx context.Context, tag *domain.NodeTag) error {
	return nil
}

func (r *NodeTagRepository) GetAll(ctx context.Context) ([]*domain.NodeTag, error) {
	return nil, nil
}

func (r *NodeTagRepository) FindByNode(ctx context.Context, nodeID uuid.UUID) ([]*domain.NodeTag, error) {
	return nil, nil
}

func (r *NodeTagRepository) FindByTag(ctx context.Context, tag string) ([]*domain.NodeTag, error) {
	return nil, nil
}

func (r *NodeTagRepository) DeleteByID(ctx context.Context, nodeID uuid.UUID, tag string) error {
	return nil
}
