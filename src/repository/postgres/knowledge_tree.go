package postgres

import (
	"context"
	"errors"
	"fmt"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type KTreeRepository struct {
	conn *pgx.Conn
}

func NewKTreeRepository(conn *pgx.Conn) *KTreeRepository {
	return &KTreeRepository{conn: conn}
}

func (r *KTreeRepository) GetAll() ([]*domain.KTree, error) {
	rows, err := r.conn.Query(context.Background(), `
		SELECT id, name, created_at, updated_at
		FROM ktrees
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trees []*domain.KTree

	for rows.Next() {
		tree := &domain.KTree{}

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

func (r *KTreeRepository) GetAllSorted() ([]*domain.KTree, error) {
	rows, err := r.conn.Query(context.Background(), `
		SELECT id, name, created_at, updated_at
		FROM ktrees
		ORDER BY name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trees []*domain.KTree

	for rows.Next() {
		tree := &domain.KTree{}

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

func (r *KTreeRepository) Create(tree *domain.KTree) error {
	tag, err := r.conn.Exec(context.Background(), `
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

func (r *KTreeRepository) FindByID(id uuid.UUID) (*domain.KTree, error) {
	row := r.conn.QueryRow(context.Background(), `
			SELECT id, name, created_at, updated_at
			FROM ktrees
			WHERE id=$1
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no knowledge tree found for id %s", id.String())
		}
		return nil, err
	}

	return tree, nil
}

func (r *KTreeRepository) FindByName(name string) (*domain.KTree, error) {
	row := r.conn.QueryRow(context.Background(), `
			SELECT id, name, created_at, updated_at
			FROM ktrees
			WHERE name=$1
		`,
		name,
	)

	tree := &domain.KTree{}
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

func (r *KTreeRepository) DeleteByID(id uuid.UUID) error {
	ctx := context.Background()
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
