CREATE TABLE nodes (
    id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
    ktree_id UUID NOT NULL REFERENCES ktrees(id),
    parent_id UUID REFERENCES nodes(id),
    name TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
