CREATE TABLE articles (
    id UUID PRIMARY KEY,
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    category_id UUID REFERENCES categories(id) ON DELETE RESTRICT,
    cover_media_id UUID REFERENCES media(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL CHECK (length(btrim(title)) > 0),
    slug VARCHAR(220) NOT NULL UNIQUE CHECK (length(btrim(slug)) > 0),
    excerpt VARCHAR(500),
    content TEXT NOT NULL,
    seo_title VARCHAR(200),
    seo_description VARCHAR(320),
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published', 'archived')),
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CHECK (status <> 'published' OR published_at IS NOT NULL)
);

CREATE INDEX articles_public_listing_idx
    ON articles (published_at DESC)
    WHERE status = 'published' AND deleted_at IS NULL;
CREATE INDEX articles_category_listing_idx
    ON articles (category_id, published_at DESC)
    WHERE status = 'published' AND deleted_at IS NULL;
CREATE INDEX articles_author_id_idx ON articles (author_id);
