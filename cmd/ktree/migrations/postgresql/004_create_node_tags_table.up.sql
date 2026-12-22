CREATE TABLE node_tags (
    node_id UUID NOT NULL
        REFERENCES nodes(id) ON DELETE CASCADE,
    tag TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (node_id, tag)
);

CREATE INDEX idx_node_tags_tag ON node_tags (tag);
