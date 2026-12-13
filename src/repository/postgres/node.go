package postgres

import (
	"context"
	"errors"
	"fmt"
	"jakegodsall/knowledge-graph/src/domain"
	"uuid"

	"github.com/jackc/pgx/v5"
)

type NodeRepository struct {
	conn *pgx.Conn
}

func NewNodeRepository(conn *pgx.Conn) *NodeRepository {
	return &NodeRepository{conn: conn}
}

func (r *NodeRepository) Create(ctx context.Context, node *domain.Node) error {
	tag, err := r.conn.Exec(ctx, `
			INSERT INTO nodes (id, ktree_id, parent_id, name, status, position, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
		&node.ID,
		&node.GraphID,
		&node.ParentID,
		&node.Name,
		&node.Status,
		&node.Position,
		&node.CreatedAt,
		&node.UpdatedAt,
	)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return errors.New("node could not be created")
	}

	return nil
}

func (r *NodeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Node, error) {
	row := r.conn.QueryRow(ctx, `
			SELECT id, ktree_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE id = $1
		`,
		id,
	)

	node := &domain.Node{}

	if err := row.Scan(
		&node.ID,
		&node.GraphID,
		&node.ParentID,
		&node.Name,
		&node.Status,
		&node.Position,
		&node.CreatedAt,
		&node.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no node found for id %s", id.String())
		}

		return nil, err
	}

	return node, nil
}
