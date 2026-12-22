package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"jakegodsall/ktree/src/domain"
	"strings"
	"time"

	"github.com/google/uuid"
)

type KTreeRepository struct {
	db *sql.DB
}

func NewKTreeRepository(db *sql.DB) *KTreeRepository {
	return &KTreeRepository{
		db: db,
	}
}

func (r *KTreeRepository) GetAll(ctx context.Context) ([]*domain.KTree, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, created_at, updated_at
		FROM knowledge_trees
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	trees := []*domain.KTree{}

	for rows.Next() {
		tree := &domain.KTree{}

		if err := rows.Scan(
			&tree.ID,
			&tree.Name,
			&tree.CreatedAt,
			&tree.UpdatedAt,
		); err != nil {
			return nil, err
		}

		trees = append(trees, tree)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trees, nil
}

func (r *KTreeRepository) GetAllSorted(ctx context.Context) ([]*domain.KTree, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, created_at, updated_at
		FROM knowledge_trees
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trees := []*domain.KTree{}

	for rows.Next() {
		tree := &domain.KTree{}

		if err := rows.Scan(
			&tree.ID,
			&tree.Name,
			&tree.CreatedAt,
			&tree.UpdatedAt,
		); err != nil {
			return nil, err
		}

		trees = append(trees, tree)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trees, nil
}

func (r *KTreeRepository) Create(ctx context.Context, tree *domain.KTree) error {
	res, err := r.db.ExecContext(ctx, `
			INSERT INTO knowledge_trees (id, name, created_at, updated_at)
			VALUES (?, ?, ?, ?)
		`,
		tree.ID,
		tree.Name,
		tree.CreatedAt,
		tree.UpdatedAt,
	)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("error creating knowledge tree %s", tree.ID.String())
	}

	return nil
}

func (r *KTreeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.KTree, error) {
	row := r.db.QueryRowContext(ctx, `
			SELECT id, name, created_at, updated_at
			FROM knowledge_trees
			WHERE id = ?
		`,
		id,
	)

	tree := &domain.KTree{}

	if err := row.Scan(
		&tree.ID,
		&tree.Name,
		&tree.CreatedAt,
		&tree.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no knowledge tree found for id %s", id.String())
		}
		return nil, err
	}

	return tree, nil
}

func (r *KTreeRepository) FindByName(ctx context.Context, name string) (*domain.KTree, error) {
	row := r.db.QueryRowContext(ctx, `
			SELECT id, name, created_at, updated_at
			FROM knowledge_trees
			WHERE LOWER(name) = LOWER(?)
		`,
		strings.ToLower(name),
	)

	tree := &domain.KTree{}

	if err := row.Scan(
		&tree.ID,
		&tree.Name,
		&tree.CreatedAt,
		&tree.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no knowledge tree found with name %s", name)
		}
		return nil, err
	}

	return tree, nil
}

func (r *KTreeRepository) Rename(ctx context.Context, id uuid.UUID, name string) error {
	res, err := r.db.ExecContext(ctx, `
			UPDATE knowledge_trees
			SET name = ?, updated_at = ?
			WHERE id = ?
		`,
		name,
		time.Now(),
		id,
	)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("tree %s not found", id.String())
	}

	return nil
}

func (r *KTreeRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	// nodes.graph_id has no foreign key, so remove the tree's nodes first.
	if _, err := tx.ExecContext(ctx, "DELETE FROM nodes WHERE graph_id = ?", id); err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx, "DELETE FROM knowledge_trees WHERE id = ?", id)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("error deleting knowledge tree %s", id.String())
	}

	return tx.Commit()
}
