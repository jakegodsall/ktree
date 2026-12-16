package postgres

import (
	"context"
	"fmt"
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
	rows, err := r.conn.Query(ctx, "SELECT node_id, requires_node_id, created_at FROM node_prerequisites")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reqs := []*domain.Prerequisite{}

	for rows.Next() {
		req := &domain.Prerequisite{}

		if err := rows.Scan(
			&req.NodeID,
			&req.RequiresNodeID,
			&req.CreatedAt,
		); err != nil {
			return nil, err
		}

		reqs = append(reqs, req)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return reqs, nil
}

func (r *PrerequisiteRepository) FindByNode(ctx context.Context, nodeID uuid.UUID) ([]*domain.Prerequisite, error) {
	rows, err := r.conn.Query(ctx, `
			SELECT node_id, requires_node_id, created_at
			FROM node_prerequisites
			WHERE node_id = $1
		`,
		nodeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reqs := []*domain.Prerequisite{}

	for rows.Next() {
		req := &domain.Prerequisite{}

		if err := rows.Scan(
			&req.NodeID,
			&req.RequiresNodeID,
			&req.CreatedAt,
		); err != nil {
			return nil, err
		}

		reqs = append(reqs, req)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return reqs, nil
}

func (r *PrerequisiteRepository) FindDependents(ctx context.Context, nodeID uuid.UUID) ([]*domain.Prerequisite, error) {
	rows, err := r.conn.Query(ctx, `
			SELECT node_id, requires_node_id, created_at
			FROM node_prerequisites
			WHERE requires_node_id = $1
		`,
		nodeID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reqs := []*domain.Prerequisite{}

	for rows.Next() {
		req := &domain.Prerequisite{}

		if err := rows.Scan(
			&req.NodeID,
			&req.RequiresNodeID,
			&req.CreatedAt,
		); err != nil {
			return nil, err
		}

		reqs = append(reqs, req)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return reqs, nil
}

func (r *PrerequisiteRepository) DeleteByID(ctx context.Context, nodeID uuid.UUID, requiresNodeID uuid.UUID) error {
	tag, err := r.conn.Exec(ctx, `
			DELETE FROM node_prerequisites WHERE node_id = $1 AND requires_node_id = $2
		`,
		nodeID,
		requiresNodeID,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("prerequisite %s -> %s could not be deleted", nodeID.String(), requiresNodeID.String())
	}

	return nil
}
