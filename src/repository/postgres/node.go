package postgres

import (
	"context"
	"errors"
	"fmt"
	"jakegodsall/ktree/src/domain"
	"strings"

	"github.com/google/uuid"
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
		node.ID,
		node.GraphID,
		node.ParentID,
		node.Name,
		node.Status,
		node.Position,
		node.CreatedAt,
		node.UpdatedAt,
	)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("node %s could not be created", node.ID.String())
	}

	return nil
}

func (r *NodeRepository) CountNodesByTree(ctx context.Context, treeID uuid.UUID) (int, int, error) {
	row := r.conn.QueryRow(ctx, `
			SELECT
				COUNT(*) AS total,
				COUNT(CASE WHEN status = 'complete' THEN 1 END) AS completed
			FROM nodes
			WHERE ktree_id = $1
		`,
		treeID,
	)

	var total int
	var completed int

	if err := row.Scan(&total, &completed); err != nil {
		return 0, 0, err
	}

	return total, completed, nil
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

func (r *NodeRepository) FindByIDPrefix(ctx context.Context, prefix string) ([]*domain.Node, error) {
	prefix = strings.ToLower(prefix)

	return r.queryForCollection(ctx, `
			SELECT id, ktree_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE substr(id, 1, length($1)) = $2
		`,
		prefix,
		prefix,
	)
}

func (r *NodeRepository) FindByTree(ctx context.Context, treeID uuid.UUID) ([]*domain.Node, error) {
	return r.queryForCollection(ctx, `
			SELECT id, ktree_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE ktree_id = $1
		`,
		treeID,
	)
}

func (r *NodeRepository) FindRoots(ctx context.Context, treeID uuid.UUID) ([]*domain.Node, error) {
	return r.queryForCollection(ctx, `
			SELECT id, ktree_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE ktree_id = $1 AND parent_id IS NULL
			ORDER BY position
		`,
		treeID,
	)
}

func (r *NodeRepository) FindChildren(ctx context.Context, parentID uuid.UUID) ([]*domain.Node, error) {
	return r.queryForCollection(ctx, `
			SELECT id, ktree_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE parent_id = $1
			ORDER BY position
		`,
		parentID,
	)
}

func (r *NodeRepository) Search(ctx context.Context, query string, limit int) ([]*domain.Node, error) {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)

	return r.queryForCollection(ctx, `
			SELECT id, ktree_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE name LIKE $1 ESCAPE '\'
			ORDER BY length(name), name
			LIMIT $2
		`,
		"%"+escaped+"%",
		limit,
	)
}

func (r *NodeRepository) InsertAt(ctx context.Context, node *domain.Node, index int) error {
	return nil
}

func (r *NodeRepository) Move(ctx context.Context, id uuid.UUID, parentID *uuid.UUID, index int) error {
	return nil
}

func (r *NodeRepository) PromoteToTree(ctx context.Context, nodeID uuid.UUID, newTree *domain.KTree) error {
	return nil
}

func (r *NodeRepository) DemoteTree(ctx context.Context, treeID uuid.UUID, node *domain.Node, index int, newTree *domain.KTree) error {
	return nil
}

func (r *NodeRepository) Update(ctx context.Context, node *domain.Node) error {
	tag, err := r.conn.Exec(ctx, `
			UPDATE nodes
			SET ktree_id = $1, parent_id = $2, name = $3, status = $4, position = $5, updated_at = $6
			WHERE id = $7
		`,
		node.GraphID,
		node.ParentID,
		node.Name,
		node.Status,
		node.Position,
		node.UpdatedAt,
		node.ID,
	)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("node %s could not be updated", node.ID.String())
	}

	return nil
}

func (r *NodeRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tx, err := r.conn.BeginTx(ctx, pgx.TxOptions{})

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var ktreeID uuid.UUID
	var parentID *uuid.UUID
	var position uint16

	if err := tx.QueryRow(ctx, "SELECT ktree_id, parent_id, position FROM nodes WHERE id = $1", id).
		Scan(&ktreeID, &parentID, &position); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("node %s could not be deleted", id.String())
		}
		return err
	}

	_, err = tx.Exec(ctx, `
			WITH RECURSIVE subtree(id) AS (
				SELECT $1
				UNION ALL
				SELECT n.id FROM nodes n JOIN subtree s ON n.parent_id = s.id
			)
			DELETE FROM nodes WHERE id IN subtree
		`,
		id,
	)

	if err != nil {
		return err
	}

	if err := r.closeGap(ctx, tx, ktreeID, parentID, position, id); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *NodeRepository) queryForCollection(ctx context.Context, query string, args ...any) ([]*domain.Node, error) {
	rows, err := r.conn.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	nodes := []*domain.Node{}

	for rows.Next() {
		node := &domain.Node{}

		if err := rows.Scan(
			&node.ID,
			&node.GraphID,
			&node.ParentID,
			&node.Name,
			&node.Status,
			&node.Position,
			&node.CreatedAt,
			&node.UpdatedAt,
		); err != nil {
			return nil, err
		}

		nodes = append(nodes, node)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return nodes, nil
}

func (r *NodeRepository) closeGap(
	ctx context.Context,
	tx pgx.Tx,
	ktreeID uuid.UUID,
	parentID *uuid.UUID,
	position uint16,
	exclude uuid.UUID,
) error {
	_, err := tx.Exec(ctx, `
			UPDATE nodes
			SET position = position - 1
			WHERE
				ktree_id = $1
			AND
				parent_id IS $2
			AND
				position > $3
			AND
				id <> $4
		`,
		ktreeID,
		parentID,
		position,
		exclude,
	)

	return err
}
