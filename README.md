# ktree

A CLI for managing hierarchical knowledge trees, backed by SQLite. Useful for tracking learning curricula, skill trees, or any structured topic hierarchy.

Also exposes an MCP server so AI tools can read and update trees directly.

## Install

```sh
make install
```

Builds the binary and copies it to `~/.local/bin/ktree`. The database lives at `~/.ktree/ktree.db`.

## Usage

```
ktree <command> [arguments]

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
```

`<tree>` is a tree name or ID. `<node>` is a node ID or any unique prefix of one, as printed by `show`.

Completing a node auto-propagates up the tree — a parent is marked complete when all its children are. Uncompleting propagates upward too.

## MCP Server

```sh
ktree mcp
```

Starts an MCP server over stdio for use with Claude or other MCP-compatible clients.
