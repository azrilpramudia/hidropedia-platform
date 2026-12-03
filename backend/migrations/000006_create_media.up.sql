CREATE TABLE media (
    id UUID PRIMARY KEY,
    uploaded_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    original_name VARCHAR(255) NOT NULL CHECK (length(btrim(original_name)) > 0),
    object_key VARCHAR(500) NOT NULL UNIQUE CHECK (length(btrim(object_key)) > 0),
    mime_type VARCHAR(100) NOT NULL CHECK (mime_type IN ('image/jpeg', 'image/png', 'image/webp')),
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    alt_text VARCHAR(300),
    width INTEGER CHECK (width IS NULL OR width > 0),
    height INTEGER CHECK (height IS NULL OR height > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX media_uploaded_by_idx ON media (uploaded_by);
