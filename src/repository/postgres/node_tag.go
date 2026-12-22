package postgres

import (
	"context"
	"fmt"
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
	res, err := r.conn.Exec(ctx, `
			INSERT INTO node_tags (node_id, tag, created_at)
			VALUES ($1, $2, $3)
		`,
		tag.NodeID,
		tag.Tag,
		tag.CreatedAt,
	)

	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("could not insert tag %s", tag.NodeID.String())
	}

	return nil
}

func (r *NodeTagRepository) GetAll(ctx context.Context) ([]*domain.NodeTag, error) {
	rows, err := r.conn.Query(ctx, `
		SELECT node_id, tag, created_at
		FROM node_tags
	`)

	if err != nil {
		return nil, err
	}

	nodeTags := []*domain.NodeTag{}

	for rows.Next() {
		nodeTag := domain.NodeTag{}

		if err := rows.Scan(
			&nodeTag.NodeID,
			&nodeTag.Tag,
			&nodeTag.CreatedAt,
		); err != nil {
			return nil, err
		}

		nodeTags = append(nodeTags, &nodeTag)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("could not retrieve node tags")
	}

	return nodeTags, nil
}

func (r *NodeTagRepository) FindByNode(ctx context.Context, nodeID uuid.UUID) ([]*domain.NodeTag, error) {
	rows, err := r.conn.Query(ctx, `
			SELECT node_id, tag, created_at
			FROM node_tags
			WHERE node_id = $1
		`,
		nodeID,
	)

	if err != nil {
		return nil, err
	}

	nodeTags := []*domain.NodeTag{}

	for rows.Next() {
		nodeTag := domain.NodeTag{}

		if err := rows.Scan(
			&nodeTag.NodeID,
			&nodeTag.Tag,
			&nodeTag.CreatedAt,
		); err != nil {
			return nil, err
		}

		nodeTags = append(nodeTags, &nodeTag)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("could not retrieve node tags")
	}

	return nodeTags, nil
}

func (r *NodeTagRepository) FindByTag(ctx context.Context, tag string) ([]*domain.NodeTag, error) {
	rows, err := r.conn.Query(ctx, `
			SELECT node_id, tag, created_at
			FROM node_tags
			WHERE tag = $1
		`,
		tag,
	)

	if err != nil {
		return nil, err
	}

	nodeTags := []*domain.NodeTag{}

	for rows.Next() {
		nodeTag := &domain.NodeTag{}

		if err := rows.Scan(
			&nodeTag.NodeID,
			&nodeTag.Tag,
			&nodeTag.CreatedAt,
		); err != nil {
			return nil, err
		}

		nodeTags = append(nodeTags, nodeTag)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return nodeTags, nil
}

func (r *NodeTagRepository) Delete(ctx context.Context, nodeID uuid.UUID, tag string) error {
	res, err := r.conn.Exec(ctx, "DELETE FROM node_tags WHERE node_id = $1 AND tag = $2", nodeID, tag)

	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("could not delete row tag %s", nodeID.String())
	}

	return nil
}

func (r *NodeTagRepository) DeleteAll(ctx context.Context, nodeID uuid.UUID) error {
	_, err := r.conn.Exec(ctx, "DELETE FROM node_tags WHERE node_id = $1", nodeID)
	return err
}
