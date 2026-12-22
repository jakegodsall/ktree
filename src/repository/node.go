package repository

import (
	"context"
	"jakegodsall/ktree/src/domain"

	"github.com/google/uuid"
)

type NodeRepository interface {
	Create(ctx context.Context, node *domain.Node) error
	CountNodesByTree(ctx context.Context, treeID uuid.UUID) (int, int, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Node, error)
	// FindByIDPrefix returns every node whose ID starts with prefix, so short
	// IDs can be used on the command line.
	FindByIDPrefix(ctx context.Context, prefix string) ([]*domain.Node, error)
	FindByTree(ctx context.Context, graphID uuid.UUID) ([]*domain.Node, error)
	FindRoots(ctx context.Context, graphID uuid.UUID) ([]*domain.Node, error)
	FindChildren(ctx context.Context, parentID uuid.UUID) ([]*domain.Node, error)
	// Search returns up to limit nodes whose name contains query, ignoring case.
	Search(ctx context.Context, query string, limit int) ([]*domain.Node, error)
	// InsertAt creates the node at a 0-based index among its siblings, moving
	// later siblings down one. An index past the end appends. It sets
	// node.Position.
	InsertAt(ctx context.Context, node *domain.Node, index int) error
	// Move puts the node, with its subtree, at a 0-based index under a new
	// parent in the same tree (nil for the top level). It fails if the new
	// parent is the node itself or one of its descendants.
	Move(ctx context.Context, id uuid.UUID, parentID *uuid.UUID, index int) error
	// PromoteToTree moves the node and its entire subtree into a new knowledge
	// tree, removing it from its current tree. The new tree record is created
	// atomically in the same transaction.
	PromoteToTree(ctx context.Context, nodeID uuid.UUID, newTree *domain.KTree) error
	// DemoteTree is the reverse of PromoteToTree. It inserts node (its
	// GraphID and ParentID say where) at a 0-based index among its siblings,
	// moves every node of tree treeID into node's tree with the old top-level
	// nodes as node's children, and deletes tree treeID. If newTree is not
	// nil it is created first, in the same transaction, as node's tree.
	DemoteTree(ctx context.Context, treeID uuid.UUID, node *domain.Node, index int, newTree *domain.KTree) error
	Update(ctx context.Context, node *domain.Node) error
	// DeleteByID deletes the node and all of its descendants, and closes the
	// gap among its siblings.
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
