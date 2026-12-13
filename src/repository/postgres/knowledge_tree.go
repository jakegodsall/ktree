package postgres

import (
	"context"
	"errors"
	"fmt"
	"jakegodsall/knowledge-graph/src/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type KnowledgeTreeRepository struct {
	conn *pgx.Conn
}

func NewKnowledgeTreeRepository(conn *pgx.Conn) *KnowledgeTreeRepository {
	return &KnowledgeTreeRepository{conn: conn}
}

func (r *KnowledgeTreeRepository) GetAll(ctx context.Context) ([]*domain.KnowledgeTree, error) {
	rows, err := r.conn.Query(ctx, `
		SELECT id, name, created_at, updated_at
		FROM ktrees
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trees []*domain.KnowledgeTree

	for rows.Next() {
		tree := &domain.KnowledgeTree{}

		if err = rows.Scan(
			&tree.ID,
			&tree.Name,
			&tree.CreatedAt,
			&tree.UpdatedAt,
		); err != nil {
			return nil, err
		}

		trees = append(trees, tree)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return trees, nil
}

func (r *KnowledgeTreeRepository) Create(ctx context.Context, tree *domain.KnowledgeTree) error {
	tag, err := r.conn.Exec(ctx, `
			INSERT INTO ktrees (id, name, created_at, updated_at)
			VALUES ($1, $2, $3, $4)
		`,
		tree.ID,
		tree.Name,
		tree.CreatedAt,
		tree.UpdatedAt,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return errors.New("ktree could not be created")
	}

	return nil
}

func (r *KnowledgeTreeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.KnowledgeTree, error) {
	row := r.conn.QueryRow(ctx, `
			SELECT id, name, created_at, updated_at
			FROM ktrees
			WHERE id=$1
		`,
		id,
	)

	tree := &domain.KnowledgeTree{}
	if err := row.Scan(
		&tree.ID,
		&tree.Name,
		&tree.CreatedAt,
		&tree.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no knowledge tree found for id %s", id.String())
		}
		return nil, err
	}

	return tree, nil
}

func (r *KnowledgeTreeRepository) FindByName(ctx context.Context, name string) (*domain.KnowledgeTree, error) {
	row := r.conn.QueryRow(ctx, `
			SELECT id, name, created_at, updated_at
			FROM ktrees
			WHERE name=$1
		`,
		name,
	)

	tree := &domain.KnowledgeTree{}
	if err := row.Scan(
		&tree.ID,
		&tree.Name,
		&tree.CreatedAt,
		&tree.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no knowledge tree found with name %s", name)
		}
		return nil, err
	}

	return tree, nil
}

func (r *KnowledgeTreeRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tx, err := r.conn.BeginTx(ctx, pgx.TxOptions{})

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, "DELETE FROM nodes WHERE graph_id = $1", id); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, "DELETE FROM ktrees WHERE id = $1", id)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return errors.New("ktree not found")
	}

	return tx.Commit(ctx)
}
