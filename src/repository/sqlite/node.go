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

type NodeRepository struct {
	db *sql.DB
}

func NewNodeRepository(db *sql.DB) *NodeRepository {
	return &NodeRepository{
		db: db,
	}
}

func (r *NodeRepository) Create(ctx context.Context, node *domain.Node) error {
	res, err := r.db.ExecContext(ctx, `
			INSERT INTO nodes (id, graph_id, parent_id, name, status, position, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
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

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("could not create the node %s", node.ID.String())
	}

	return nil
}

func (r *NodeRepository) CountNodesByTree(ctx context.Context, treeID uuid.UUID) (int, int, error) {
	row := r.db.QueryRowContext(ctx, `
			SELECT
				COUNT(*) AS total,
				COUNT(CASE WHEN status = "complete" THEN 1 END) AS completed
			FROM nodes
			WHERE graph_id = ?
		`,
		treeID,
	)

	var total int
	var completed int

	if err := row.Scan(
		&total,
		&completed,
	); err != nil {
		return 0, 0, err
	}

	return total, completed, nil
}

func (r *NodeRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Node, error) {
	row := r.db.QueryRowContext(ctx, `
			SELECT id, graph_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE id = ?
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
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no node found for id %s", id)
		}
		return nil, err
	}

	return node, nil
}

func (r *NodeRepository) FindByIDPrefix(ctx context.Context, prefix string) ([]*domain.Node, error) {
	prefix = strings.ToLower(prefix)

	return r.query(ctx, `
			SELECT id, graph_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE substr(id, 1, length(?)) = ?
		`,
		prefix,
		prefix,
	)
}

func (r *NodeRepository) FindByTree(ctx context.Context, graphID uuid.UUID) ([]*domain.Node, error) {
	return r.query(ctx, `
			SELECT id, graph_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE graph_id = ?
			ORDER BY position
		`,
		graphID,
	)
}

func (r *NodeRepository) FindRoots(ctx context.Context, graphID uuid.UUID) ([]*domain.Node, error) {
	return r.query(ctx, `
			SELECT id, graph_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE graph_id = ? AND parent_id IS NULL
			ORDER BY position
		`,
		graphID,
	)
}

func (r *NodeRepository) FindChildren(ctx context.Context, parentID uuid.UUID) ([]*domain.Node, error) {
	return r.query(ctx, `
			SELECT id, graph_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE parent_id = ?
			ORDER BY position
		`,
		parentID,
	)
}

func (r *NodeRepository) Search(ctx context.Context, query string, limit int) ([]*domain.Node, error) {
	// escape LIKE wildcards so "%" and "_" in the query match literally
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)

	// shortest names first, so exact and near-exact matches come out on top
	return r.query(ctx, `
			SELECT id, graph_id, parent_id, name, status, position, created_at, updated_at
			FROM nodes
			WHERE name LIKE ? ESCAPE '\'
			ORDER BY length(name), name
			LIMIT ?
		`,
		"%"+escaped+"%",
		limit,
	)
}

func (r *NodeRepository) query(ctx context.Context, query string, args ...any) ([]*domain.Node, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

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

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nodes, nil
}

func (r *NodeRepository) Update(ctx context.Context, node *domain.Node) error {
	res, err := r.db.ExecContext(ctx, `
			UPDATE nodes
			SET graph_id = ?, parent_id = ?, name = ?, status = ?, position = ?, updated_at = ?
			WHERE id = ?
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

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("node %s could not be updated", node.ID.String())
	}

	return nil
}

func (r *NodeRepository) InsertAt(ctx context.Context, node *domain.Node, index int) error {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	node.Position = uint16(index)

	if err := shiftSiblings(ctx, tx, node.GraphID, node.ParentID, node.Position, uuid.Nil); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
			INSERT INTO nodes (id, graph_id, parent_id, name, status, position, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`,
		node.ID,
		node.GraphID,
		parentArg(node.ParentID),
		node.Name,
		node.Status,
		node.Position,
		node.CreatedAt,
		node.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *NodeRepository) Move(ctx context.Context, id uuid.UUID, parentID *uuid.UUID, index int) error {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	var graphID uuid.UUID
	var oldParent *uuid.UUID
	var oldPosition uint16

	err = tx.QueryRowContext(ctx, "SELECT graph_id, parent_id, position FROM nodes WHERE id = ?", id).
		Scan(&graphID, &oldParent, &oldPosition)

	if err == sql.ErrNoRows {
		return fmt.Errorf("no node found for id %s", id)
	}

	if err != nil {
		return err
	}

	if parentID != nil {
		var parentGraph uuid.UUID

		err := tx.QueryRowContext(ctx, "SELECT graph_id FROM nodes WHERE id = ?", *parentID).Scan(&parentGraph)

		if err == sql.ErrNoRows {
			return fmt.Errorf("no node found for id %s", *parentID)
		}

		if err != nil {
			return err
		}

		if parentGraph != graphID {
			return fmt.Errorf("node %s can't move to another tree", id)
		}

		var insideSubtree bool

		err = tx.QueryRowContext(ctx, `
				WITH RECURSIVE subtree(id) AS (
					SELECT ?
					UNION ALL
					SELECT n.id FROM nodes n JOIN subtree s ON n.parent_id = s.id
				)
				SELECT EXISTS (SELECT 1 FROM subtree WHERE id = ?)
			`,
			id,
			*parentID,
		).Scan(&insideSubtree)

		if err != nil {
			return err
		}

		if insideSubtree {
			return fmt.Errorf("node %s can't move under itself or one of its descendants", id)
		}
	}

	// close the gap at the old position, then open one at the new position
	if err := closeGap(ctx, tx, graphID, oldParent, oldPosition, id); err != nil {
		return err
	}

	if err := shiftSiblings(ctx, tx, graphID, parentID, uint16(index), id); err != nil {
		return err
	}

	_, err = tx.ExecContext(
		ctx,
		"UPDATE nodes SET parent_id = ?, position = ?, updated_at = ? WHERE id = ?",
		parentArg(parentID),
		uint16(index),
		time.Now(),
		id,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *NodeRepository) PromoteToTree(ctx context.Context, nodeID uuid.UUID, newTree *domain.KTree) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var graphID uuid.UUID
	var parentID *uuid.UUID
	var position uint16

	err = tx.QueryRowContext(ctx, "SELECT graph_id, parent_id, position FROM nodes WHERE id = ?", nodeID).
		Scan(&graphID, &parentID, &position)
	if err == sql.ErrNoRows {
		return fmt.Errorf("no node found for id %s", nodeID)
	}
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		"INSERT INTO knowledge_trees (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)",
		newTree.ID, newTree.Name, newTree.CreatedAt, newTree.UpdatedAt,
	)
	if err != nil {
		return err
	}

	now := time.Now()

	_, err = tx.ExecContext(ctx, `
			WITH RECURSIVE subtree(id) AS (
				SELECT ?
				UNION ALL
				SELECT n.id FROM nodes n JOIN subtree s ON n.parent_id = s.id
			)
			UPDATE nodes SET graph_id = ?, updated_at = ?
			WHERE id IN (SELECT id FROM subtree)
		`, nodeID, newTree.ID, now)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		"UPDATE nodes SET parent_id = NULL, position = 0, updated_at = ? WHERE id = ?",
		now, nodeID,
	)
	if err != nil {
		return err
	}

	if err := closeGap(ctx, tx, graphID, parentID, position, nodeID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *NodeRepository) DemoteTree(ctx context.Context, treeID uuid.UUID, node *domain.Node, index int, newTree *domain.KTree) error {
	if node.GraphID == treeID {
		return fmt.Errorf("a tree can't be demoted into itself")
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM knowledge_trees WHERE id = ?)", treeID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("no knowledge tree found for id %s", treeID)
	}

	if newTree != nil {
		_, err = tx.ExecContext(ctx,
			"INSERT INTO knowledge_trees (id, name, created_at, updated_at) VALUES (?, ?, ?, ?)",
			newTree.ID, newTree.Name, newTree.CreatedAt, newTree.UpdatedAt,
		)
		if err != nil {
			return err
		}
	}

	if node.ParentID != nil {
		var parentGraph uuid.UUID
		err := tx.QueryRowContext(ctx, "SELECT graph_id FROM nodes WHERE id = ?", *node.ParentID).Scan(&parentGraph)
		if err == sql.ErrNoRows {
			return fmt.Errorf("no node found for id %s", *node.ParentID)
		}
		if err != nil {
			return err
		}
		if parentGraph != node.GraphID {
			return fmt.Errorf("parent %s is not in tree %s", *node.ParentID, node.GraphID)
		}
	}

	node.Position = uint16(index)

	if err := shiftSiblings(ctx, tx, node.GraphID, node.ParentID, node.Position, uuid.Nil); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
			INSERT INTO nodes (id, graph_id, parent_id, name, status, position, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`,
		node.ID, node.GraphID, parentArg(node.ParentID), node.Name, node.Status, node.Position, node.CreatedAt, node.UpdatedAt,
	)
	if err != nil {
		return err
	}

	now := time.Now()

	// the old top-level nodes keep their positions, now as node's children
	_, err = tx.ExecContext(ctx,
		"UPDATE nodes SET parent_id = ?, updated_at = ? WHERE graph_id = ? AND parent_id IS NULL",
		node.ID, now, treeID,
	)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, "UPDATE nodes SET graph_id = ?, updated_at = ? WHERE graph_id = ?", node.GraphID, now, treeID)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM knowledge_trees WHERE id = ?", treeID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *NodeRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	var graphID uuid.UUID
	var parentID *uuid.UUID
	var position uint16

	err = tx.QueryRowContext(ctx, "SELECT graph_id, parent_id, position FROM nodes WHERE id = ?", id).
		Scan(&graphID, &parentID, &position)

	if err == sql.ErrNoRows {
		return fmt.Errorf("node %s could not be deleted", id.String())
	}

	if err != nil {
		return err
	}

	// nodes.parent_id has no foreign key, so walk the subtree explicitly.
	// Prerequisites and tags are removed by their ON DELETE CASCADE.
	_, err = tx.ExecContext(ctx, `
			WITH RECURSIVE subtree(id) AS (
				SELECT ?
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

	if err := closeGap(ctx, tx, graphID, parentID, position, id); err != nil {
		return err
	}

	return tx.Commit()
}

// parentArg turns a missing parent into SQL NULL. `parent_id IS ?` then
// matches top-level nodes as well as children.
func parentArg(parentID *uuid.UUID) any {
	if parentID == nil {
		return nil
	}

	return parentID.String()
}

// shiftSiblings moves siblings at or after position down one to make room.
func shiftSiblings(ctx context.Context, tx *sql.Tx, graphID uuid.UUID, parentID *uuid.UUID, position uint16, exclude uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `
			UPDATE nodes SET position = position + 1
			WHERE graph_id = ? AND parent_id IS ? AND position >= ? AND id <> ?
		`,
		graphID,
		parentArg(parentID),
		position,
		exclude,
	)

	return err
}

// closeGap moves siblings after position up one once a node has left.
func closeGap(ctx context.Context, tx *sql.Tx, graphID uuid.UUID, parentID *uuid.UUID, position uint16, exclude uuid.UUID) error {
	_, err := tx.ExecContext(ctx, `
			UPDATE nodes SET position = position - 1
			WHERE graph_id = ? AND parent_id IS ? AND position > ? AND id <> ?
		`,
		graphID,
		parentArg(parentID),
		position,
		exclude,
	)

	return err
}
