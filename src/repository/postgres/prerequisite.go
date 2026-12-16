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
	tx, err := r.conn.BeginTx(ctx, pgx.TxOptions{})

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var createsCycle bool

	if err := tx.QueryRow(ctx, `
			WITH RECURSIVE required(id) AS (
				SELECT requires_node_id FROM node_prerequisites WHERE node_id = $1
				UNION
				SELECT p.requires_node_id
				FROM node_prerequisites p
				JOIN required r ON p.node_id = r.id
			)
			SELECT EXISTS (SELECT 1 FROM required WHERE id = $2)
		`,
		prerequisite.RequiresNodeID,
		prerequisite.NodeID,
	).Scan(&createsCycle); err != nil {
		return err
	}

	if createsCycle {
		return fmt.Errorf("node %s requires node %s: %w", prerequisite.NodeID.String(), prerequisite.RequiresNodeID.String(), domain.ErrPrerequisiteCycle)
	}

	tag, err := tx.Exec(ctx, `
			INSERT INTO node_prerequisites (node_id, requires_node_id, created_at)
			VALUES ($1, $2, $3)
		`,
		prerequisite.NodeID,
		prerequisite.RequiresNodeID,
		prerequisite.CreatedAt,
	)

	if isDuplicate(err) {
		return fmt.Errorf("node %s already requires node %s", prerequisite.NodeID.String(), prerequisite.RequiresNodeID.String())
	}

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("could not create prerequisite %s -> %s", prerequisite.NodeID.String(), prerequisite.RequiresNodeID.String())
	}

	return tx.Commit(ctx)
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
