CREATE TABLE contacts (
    id UUID PRIMARY KEY,
    name VARCHAR(120) NOT NULL CHECK (length(btrim(name)) > 0),
    email VARCHAR(255) NOT NULL,
    subject VARCHAR(180) NOT NULL CHECK (length(btrim(subject)) > 0),
    message TEXT NOT NULL CHECK (length(btrim(message)) > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'new'
        CHECK (status IN ('new', 'read', 'archived')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX contacts_status_created_at_idx ON contacts (status, created_at DESC);
