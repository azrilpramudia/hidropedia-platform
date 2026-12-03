CREATE TABLE tags (
    id UUID PRIMARY KEY,
    name VARCHAR(80) NOT NULL UNIQUE CHECK (length(btrim(name)) > 0),
    slug VARCHAR(100) NOT NULL UNIQUE CHECK (length(btrim(slug)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
