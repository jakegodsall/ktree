CREATE TABLE node_prerequisites (
    node_id UUID NOT NULL
        REFERENCES nodes(id) ON DELETE CASCADE,
    requires_node_id UUID NOT NULL
        REFERENCES nodes(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (node_id, requires_node_id),
    CHECK (node_id <> requires_node_id)
);

CREATE INDEX idx_node_prerequisites_requires_node_id
    ON node_prerequisites (requires_node_id);
