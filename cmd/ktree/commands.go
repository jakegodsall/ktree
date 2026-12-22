package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"jakegodsall/ktree/src/domain"
	"jakegodsall/ktree/src/lookup"
	"jakegodsall/ktree/src/repository"
	"math"
	"strings"

	"github.com/google/uuid"
)

const usage = `usage: ktree <command> [arguments]

trees:
  list                                   list all trees
  create <name>                          create a tree
  show <tree> [--node <node>]            show a tree's nodes, optionally from a subtree
  rename-tree <tree> <name>              rename an existing tree
  delete-tree <tree>                     delete a tree and all its nodes
  demote-tree <tree> (--parent <node> | --into <tree>) [--name <name>]
                                         turn a tree into a node of another
                                         tree; --into creates the tree if needed

nodes:
  add-node <tree> <name> [--parent <node>]  add a root or child node
  move-node <node> --index <n> [--parent <node>]
                                            move a node to position n among its
                                            siblings; optionally reparent it
  update-node <node> --name <name>          rename a node
  delete-node <node>                        delete a node and its children
  complete <node>                           mark a node complete
  uncomplete <node>                         mark a completed node as incomplete

study order:
  require <node> <required-node>         learn <node> after <required-node>
  unrequire <node> <required-node>       remove requirement of <required-node> from <node>
  tag <node> <tag>                       tag a node, e.g. sap-c02
  untag <node>                           untag a node

<tree> is a tree name or ID. <node> is a node ID or any unique prefix of
one, as printed by show.`

type app struct {
	trees         repository.KTreeRepository
	nodes         repository.NodeRepository
	prerequisites repository.PrerequisiteRepository
	tags          repository.NodeTagRepository
}

func (a *app) runList(args []string) error {
	ctx := context.Background()

	trees, err := a.trees.GetAllSorted(ctx)

	if err != nil {
		return err
	}

	for _, tree := range trees {
		total, completed, err := a.nodes.CountNodesByTree(ctx, tree.ID)
		if err != nil {
			return err
		}
		fmt.Printf("%s  %s (%d/%d)\n", shortID(tree.ID), tree.Name, completed, total)
	}

	return nil
}

func (a *app) runCreate(args []string) error {
	ctx := context.Background()

	if len(args) != 1 {
		return fmt.Errorf("usage: ktree create <name>")
	}

	tree := domain.NewKTree(args[0])

	if err := a.trees.Create(ctx, tree); err != nil {
		return err
	}

	fmt.Printf("created tree %s [%s]\n", tree.Name, shortID(tree.ID))
	return nil
}

func (a *app) runShow(args []string) error {
	ctx := context.Background()

	flags := flag.NewFlagSet("show", flag.ContinueOnError)
	nodeArg := flags.String("node", "", "node ID or prefix to start from")
	depthArg := flags.Int("depth", 1, "depth of tree to display")
	expandArg := flags.Bool("expand", false, "expand completed nodes")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}

	if len(positional) > 1 || (len(positional) == 0 && *nodeArg == "") {
		return fmt.Errorf("usage: ktree show <tree> [--node <node>] [--depth <depth>]")
	}

	var tree *domain.KTree
	var start *domain.Node

	if *nodeArg != "" {
		if start, err = a.resolveNode(ctx, *nodeArg); err != nil {
			return err
		}
		if tree, err = a.trees.FindByID(ctx, start.GraphID); err != nil {
			return err
		}
	} else {
		if tree, err = a.resolveTree(ctx, positional[0]); err != nil {
			return err
		}
	}

	nodes, err := a.nodes.FindByTree(ctx, tree.ID)
	if err != nil {
		return err
	}

	// group by parent; roots sit under uuid.Nil. Nodes arrive ordered by
	// position, so each group keeps its sibling order.
	children := map[uuid.UUID][]*domain.Node{}
	for _, n := range nodes {
		parent := uuid.Nil
		if n.ParentID != nil {
			parent = *n.ParentID
		}
		children[parent] = append(children[parent], n)
	}

	if start == nil {
		completed := 0
		for _, n := range nodes {
			if n.Status == domain.StatusComplete {
				completed++
			}
		}
		fmt.Printf("%s [%s]  %d/%d complete\n", tree.Name, shortID(tree.ID), completed, len(nodes))
		return a.printNodes(ctx, children, uuid.Nil, "", *expandArg, *depthArg)
	}

	done, total := subtreeCounts(children, start)
	status := "○"
	if start.Status == domain.StatusComplete {
		status = "✓"
	}
	if total > 0 {
		fmt.Printf("%s %s [%s]  %d/%d complete\n", status, start.Name, shortID(start.ID), done, total)
	} else {
		fmt.Printf("%s %s [%s]\n", status, start.Name, shortID(start.ID))
	}
	return a.printNodes(ctx, children, start.ID, "", *expandArg, *depthArg)
}

func (a *app) runRenameTree(args []string) error {
	ctx := context.Background()

	if len(args) != 2 {
		return fmt.Errorf("usage: ktree rename-tree <tree> <name>")
	}

	tree, err := a.resolveTree(ctx, args[0])

	if err != nil {
		return err
	}

	old := tree.Name

	if err := a.trees.Rename(ctx, tree.ID, args[1]); err != nil {
		return err
	}

	fmt.Printf("renamed %s to %s [%s]\n", old, args[1], shortID(tree.ID))
	return nil
}

// subtreeCounts returns how many of a node's descendants are complete, and
// how many there are. The node itself is not counted.
func subtreeCounts(children map[uuid.UUID][]*domain.Node, n *domain.Node) (done, total int) {
	for _, child := range children[n.ID] {
		total++
		if child.Status == domain.StatusComplete {
			done++
		}
		d, t := subtreeCounts(children, child)
		done += d
		total += t
	}
	return
}

func (a *app) printNodes(ctx context.Context, children map[uuid.UUID][]*domain.Node, parent uuid.UUID, indent string, expand bool, depth int) error {
	if depth == 0 {
		return nil
	}

	siblings := children[parent]

	for i, node := range siblings {
		branch, childIndent := "├── ", "│   "

		if i == len(siblings)-1 {
			branch, childIndent = "└── ", "    "
		}

		status := "○"

		if node.Status == domain.StatusComplete {
			status = "✓"
		}

		tags, err := a.tags.FindByNode(ctx, node.ID)

		if err != nil {
			return err
		}

		done, total := subtreeCounts(children, node)

		var labels strings.Builder

		for _, tag := range tags {
			labels.WriteString(" #")
			labels.WriteString(tag.Tag)
		}

		if total > 0 {
			fmt.Printf("%s%s%s %s [%s]%s %d/%d complete\n", indent, branch, status, node.Name, shortID(node.ID), labels.String(), done, total)
		} else {
			fmt.Printf("%s%s%s %s [%s]%s\n", indent, branch, status, node.Name, shortID(node.ID), labels.String())
		}
		// collapse a branch only once it and everything beneath it is complete
		if expand || node.Status != domain.StatusComplete || done != total {
			if err := a.printNodes(ctx, children, node.ID, indent+childIndent, expand, depth-1); err != nil {
				return err
			}
		}
	}

	return nil
}

func (a *app) runDeleteTree(args []string) error {
	ctx := context.Background()

	if len(args) != 1 {
		return fmt.Errorf("usage: ktree delete-tree <tree>")
	}

	tree, err := a.resolveTree(ctx, args[0])

	if err != nil {
		return err
	}

	var input string
	fmt.Printf("Confirm deletion of %s tree: (y/n) ", tree.Name)
	fmt.Scan(&input)

	if strings.ToLower(input) != "y" {
		return nil
	}

	if err := a.trees.DeleteByID(ctx, tree.ID); err != nil {
		return err
	}

	fmt.Printf("deleted tree %s\n", tree.Name)
	return nil
}

func (a *app) runDemoteTree(args []string) error {
	ctx := context.Background()

	flags := flag.NewFlagSet("demote-tree", flag.ContinueOnError)
	parentArg := flags.String("parent", "", "parent node ID or prefix")
	intoArg := flags.String("into", "", "tree to put it at the top level of")
	nameArg := flags.String("name", "", "name for the new node; defaults to the tree's name")

	positional, err := parseArgs(flags, args)

	if err != nil {
		return err
	}

	if len(positional) != 1 || (*parentArg == "") == (*intoArg == "") {
		return fmt.Errorf("usage: ktree demote-tree <tree> (--parent <node> | --into <tree>) [--name <name>]")
	}

	source, err := a.resolveTree(ctx, positional[0])

	if err != nil {
		return err
	}

	name := strings.TrimSpace(*nameArg)

	if name == "" {
		name = source.Name
	}

	var target *domain.KTree
	var newTree *domain.KTree
	var parentID *uuid.UUID

	if *parentArg != "" {
		parent, err := a.resolveNode(ctx, *parentArg)

		if err != nil {
			return err
		}

		parentID = &parent.ID

		if target, err = a.trees.FindByID(ctx, parent.GraphID); err != nil {
			return err
		}
	} else {
		trees, err := a.trees.GetAll(ctx)

		if err != nil {
			return err
		}

		for _, t := range trees {
			if t.Name == *intoArg || t.ID.String() == *intoArg {
				target = t
			}
		}

		if target == nil {
			newTree = domain.NewKTree(strings.TrimSpace(*intoArg))
			target = newTree
		}
	}

	node := domain.NewNode(target.ID, parentID, name, 0)

	if err := a.nodes.DemoteTree(ctx, source.ID, node, math.MaxInt32, newTree); err != nil {
		return err
	}

	if newTree != nil {
		fmt.Printf("created tree %s [%s]\n", newTree.Name, shortID(newTree.ID))
	}

	fmt.Printf("demoted tree %s to %s [%s] in %s\n", source.Name, node.Name, shortID(node.ID), target.Name)
	return nil
}

func (a *app) runAddNode(args []string) error {
	ctx := context.Background()

	flags := flag.NewFlagSet("add-node", flag.ContinueOnError)
	parentArg := flags.String("parent", "", "parent node ID or prefix")

	positional, err := parseArgs(flags, args)

	if err != nil {
		return err
	}

	if len(positional) != 2 {
		return fmt.Errorf("usage: ktree add-node <tree> <name> [--parent <node>]")
	}

	tree, err := a.resolveTree(ctx, positional[0])

	if err != nil {
		return err
	}

	var parentID *uuid.UUID
	var siblings []*domain.Node

	if *parentArg != "" {
		parent, err := a.resolveNode(ctx, *parentArg)

		if err != nil {
			return err
		}

		if parent.GraphID != tree.ID {
			return fmt.Errorf("parent %s [%s] is not in tree %s", parent.Name, shortID(parent.ID), tree.Name)
		}

		parentID = &parent.ID
		siblings, err = a.nodes.FindChildren(ctx, parent.ID)

		if err != nil {
			return err
		}
	} else {
		siblings, err = a.nodes.FindRoots(ctx, tree.ID)

		if err != nil {
			return err
		}
	}

	node := domain.NewNode(tree.ID, parentID, positional[1], uint16(len(siblings)))

	if err := a.nodes.Create(ctx, node); err != nil {
		return err
	}

	fmt.Printf("added %s [%s]\n", node.Name, shortID(node.ID))
	return nil
}

func (a *app) runUpdateNode(args []string) error {
	ctx := context.Background()

	flags := flag.NewFlagSet("update-node", flag.ContinueOnError)
	name := flags.String("name", "", "new name")

	positional, err := parseArgs(flags, args)

	if err != nil {
		return err
	}

	if len(positional) != 1 || *name == "" {
		return fmt.Errorf("usage: ktree update-node <node> --name <name>")
	}

	node, err := a.resolveNode(ctx, positional[0])

	if err != nil {
		return err
	}

	old := node.Name
	node.Rename(*name)

	if err := a.nodes.Update(ctx, node); err != nil {
		return err
	}

	fmt.Printf("renamed %s to %s [%s]\n", old, node.Name, shortID(node.ID))
	return nil
}

func (a *app) runMoveNode(args []string) error {
	ctx := context.Background()

	flags := flag.NewFlagSet("move-node", flag.ContinueOnError)
	indexArg := flags.Int("index", -1, "0-based position among siblings")
	parentArg := flags.String("parent", "", "new parent node ID or prefix (omit to keep current)")

	positional, err := parseArgs(flags, args)
	if err != nil {
		return err
	}

	if len(positional) != 1 || *indexArg < 0 {
		return fmt.Errorf("usage: ktree move-node <node> --index <n> [--parent <node>]")
	}

	node, err := a.resolveNode(ctx, positional[0])
	if err != nil {
		return err
	}

	var parentID *uuid.UUID

	if *parentArg != "" {
		parent, err := a.resolveNode(ctx, *parentArg)
		if err != nil {
			return err
		}
		parentID = &parent.ID
	} else {
		parentID = node.ParentID
	}

	if err := a.nodes.Move(ctx, node.ID, parentID, *indexArg); err != nil {
		return err
	}

	fmt.Printf("moved %s [%s] to position %d\n", node.Name, shortID(node.ID), *indexArg)
	return nil
}

func (a *app) runDeleteNode(args []string) error {
	ctx := context.Background()

	if len(args) != 1 {
		return fmt.Errorf("usage: ktree delete-node <node>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	if err := a.nodes.DeleteByID(ctx, node.ID); err != nil {
		return err
	}

	fmt.Printf("deleted %s [%s] and its children\n", node.Name, shortID(node.ID))
	return nil
}

func (a *app) runComplete(args []string) error {
	ctx := context.Background()

	if len(args) != 1 {
		return fmt.Errorf("usage: ktree complete <node>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	if err := a.completeRecurse(ctx, node); err != nil {
		return err
	}

	fmt.Printf("completed %s [%s]\n", node.Name, shortID(node.ID))

	return nil
}

func (a *app) completeRecurse(ctx context.Context, node *domain.Node) error {
	node.Complete()

	if err := a.nodes.Update(ctx, node); err != nil {
		return err
	}

	// top-level node
	if node.ParentID == nil {
		return nil
	}

	siblings, err := a.nodes.FindChildren(ctx, *node.ParentID)

	if err != nil {
		return err
	}

	completeSiblingsCount := 0

	for _, sibling := range siblings {
		if sibling.Status == domain.StatusComplete {
			completeSiblingsCount++
		}
	}

	// all children of parent are complete, recurse upwards
	if completeSiblingsCount == len(siblings) {
		parent, err := a.nodes.FindByID(ctx, *node.ParentID)

		if err != nil {
			return err
		}

		return a.completeRecurse(ctx, parent)
	}

	return nil
}

func (a *app) runUncomplete(args []string) error {
	ctx := context.Background()

	if len(args) != 1 {
		return fmt.Errorf("usage: ktree uncomplete <node>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	if err := a.uncompleteRecurse(ctx, node); err != nil {
		return err
	}

	fmt.Printf("complete status reverted for %s [%s]", node.Name, shortID(node.ID))
	return nil
}

func (a *app) uncompleteRecurse(ctx context.Context, node *domain.Node) error {
	node.Reopen()

	if err := a.nodes.Update(ctx, node); err != nil {
		return err
	}

	if node.ParentID == nil {
		return nil
	}

	parent, err := a.nodes.FindByID(ctx, *node.ParentID)

	if err != nil {
		return err
	}

	if parent.Status == domain.StatusComplete {
		return a.uncompleteRecurse(ctx, parent)
	}

	return nil
}

func (a *app) runRequire(args []string) error {
	ctx := context.Background()

	if len(args) != 2 {
		return fmt.Errorf("usage: ktree require <node> <required-node>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	required, err := a.resolveNode(ctx, args[1])

	if err != nil {
		return err
	}

	prerequisite, err := domain.NewPrerequisite(node.ID, required.ID)

	if err != nil {
		return err
	}

	err = a.prerequisites.Create(ctx, prerequisite)

	if errors.Is(err, domain.ErrPrerequisiteCycle) {
		return fmt.Errorf("%s already depends on %s, so it can't also be required by it", required.Name, node.Name)
	}

	if err != nil {
		return err
	}

	fmt.Printf("%s now requires %s\n", node.Name, required.Name)
	return nil
}

func (a *app) runUnrequire(args []string) error {
	ctx := context.Background()

	if len(args) != 2 {
		return fmt.Errorf("usage: ktree unrequire <node> <required-node>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	required, err := a.resolveNode(ctx, args[1])

	if err != nil {
		return err
	}

	err = a.prerequisites.Delete(ctx, node.ID, required.ID)

	if err != nil {
		return err
	}

	fmt.Printf("%s no longer requires %s\n", node.Name, required.Name)
	return nil
}

func (a *app) runTag(args []string) error {
	ctx := context.Background()

	if len(args) != 2 {
		return fmt.Errorf("usage: ktree tag <node> <tag>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	tag, err := domain.NewNodeTag(node.ID, args[1])

	if err != nil {
		return err
	}

	if err := a.tags.Create(ctx, tag); err != nil {
		return err
	}

	fmt.Printf("tagged %s #%s\n", node.Name, tag.Tag)
	return nil
}

func (a *app) runUntag(args []string) error {
	ctx := context.Background()

	if len(args) != 1 {
		return fmt.Errorf("usage: ktree untag <node>")
	}

	node, err := a.resolveNode(ctx, args[0])

	if err != nil {
		return err
	}

	err = a.tags.DeleteAll(ctx, node.ID)

	if err != nil {
		return err
	}

	fmt.Printf("tags removed from %s\n", node.Name)
	return nil
}

func (a *app) resolveTree(ctx context.Context, arg string) (*domain.KTree, error) {
	return lookup.Tree(ctx, a.trees, arg)
}

func (a *app) resolveNode(ctx context.Context, arg string) (*domain.Node, error) {
	return lookup.Node(ctx, a.nodes, arg)
}

func parseArgs(flags *flag.FlagSet, args []string) ([]string, error) {
	positional := []string{}

	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}

		args = flags.Args()

		if len(args) == 0 {
			return positional, nil
		}

		positional = append(positional, args[0])
		args = args[1:]
	}
}

func shortID(id uuid.UUID) string {
	return lookup.ShortID(id)
}
