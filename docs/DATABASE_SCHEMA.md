# Hidropedia — Database Schema

> **Database:** PostgreSQL  
> **Document version:** 1.0  
> **Scope:** MVP CMS and educational website

## 1. Database Principles

- Use PostgreSQL as the primary relational database.
- Use UUIDs as primary keys.
- Use `timestamptz` for timestamps.
- Store timestamps in UTC.
- Add indexes to columns frequently used for filtering, joins, and searches.
- Use foreign keys to maintain relational integrity.
- Store passwords as hashes.
- Store files in object storage; the database stores metadata only.
- Use versioned migrations instead of modifying the production database manually.

## 2. Entity Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ ARTICLES : writes
    CATEGORIES ||--o{ ARTICLES : classifies
    ARTICLES ||--o{ ARTICLE_TAGS : has
    TAGS ||--o{ ARTICLE_TAGS : assigned
    USERS ||--o{ USER_ROLES : receives
    ROLES ||--o{ USER_ROLES : grants
    ARTICLES o|--o| MEDIA : cover
    USERS o|--o{ MEDIA : uploads
    USERS o|--o{ SESSIONS : owns

    USERS {
        uuid id PK
        varchar name
        varchar email UK
        varchar password_hash
        boolean is_active
        timestamptz created_at
        timestamptz updated_at
    }
    ROLES {
        uuid id PK
        varchar name UK
        varchar description
    }
    USER_ROLES {
        uuid user_id PK,FK
        uuid role_id PK,FK
    }
    CATEGORIES {
        uuid id PK
        varchar name
        varchar slug UK
        text description
        timestamptz created_at
        timestamptz updated_at
    }
    ARTICLES {
        uuid id PK
        uuid author_id FK
        uuid category_id FK
        uuid cover_media_id FK
        varchar title
        varchar slug UK
        text excerpt
        text content
        varchar status
        timestamptz published_at
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    TAGS {
        uuid id PK
        varchar name
        varchar slug UK
    }
    ARTICLE_TAGS {
        uuid article_id PK,FK
        uuid tag_id PK,FK
    }
    MEDIA {
        uuid id PK
        uuid uploaded_by FK
        varchar original_name
        varchar object_key UK
        varchar mime_type
        bigint size_bytes
        varchar alt_text
        timestamptz created_at
    }
    CONTACTS {
        uuid id PK
        varchar name
        varchar email
        varchar subject
        text message
        varchar status
        timestamptz created_at
    }
    SESSIONS {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
        bytea csrf_token_hash
        timestamptz expires_at
        timestamptz revoked_at
        timestamptz created_at
    }
```

## 3. Table Definitions

### 3.1 `users`

Stores administrator and editor accounts.

| Column        | Type         | Constraints           | Description      |
| ------------- | ------------ | --------------------- | ---------------- |
| id            | UUID         | PK                    | User ID          |
| name          | VARCHAR(120) | NOT NULL              | Display name     |
| email         | VARCHAR(255) | UNIQUE, NOT NULL      | Login email      |
| password_hash | TEXT         | NOT NULL              | Password hash    |
| is_active     | BOOLEAN      | NOT NULL DEFAULT TRUE | Account status   |
| created_at    | TIMESTAMPTZ  | NOT NULL              | Creation time    |
| updated_at    | TIMESTAMPTZ  | NOT NULL              | Last update time |

Normalize email addresses to lowercase before storing and searching.

### 3.2 `roles`

| Column      | Type        | Constraints      | Description                |
| ----------- | ----------- | ---------------- | -------------------------- |
| id          | UUID        | PK               | Role ID                    |
| name        | VARCHAR(50) | UNIQUE, NOT NULL | For example: admin, editor |
| description | TEXT        | NULL             | Role description           |
| created_at  | TIMESTAMPTZ | NOT NULL         | Creation time              |

### 3.3 `user_roles`

Many-to-many join table.

| Column     | Type        | Constraints |
| ---------- | ----------- | ----------- |
| user_id    | UUID        | FK users.id |
| role_id    | UUID        | FK roles.id |
| created_at | TIMESTAMPTZ | NOT NULL    |

Composite primary key: `(user_id, role_id)`.

Even if the MVP uses only an admin role, keep this table to make role expansion easier.

### 3.4 `categories`

| Column      | Type         | Constraints      | Description      |
| ----------- | ------------ | ---------------- | ---------------- |
| id          | UUID         | PK               | Category ID      |
| name        | VARCHAR(100) | NOT NULL         | Category name    |
| slug        | VARCHAR(120) | UNIQUE, NOT NULL | Category URL     |
| description | TEXT         | NULL             | Description      |
| created_at  | TIMESTAMPTZ  | NOT NULL         | Creation time    |
| updated_at  | TIMESTAMPTZ  | NOT NULL         | Last update time |

Example categories: Hydroponics, Aquaponics, Urban Farming, Smart Farming.

### 3.5 `articles`

| Column          | Type         | Constraints                             | Description              |
| --------------- | ------------ | --------------------------------------- | ------------------------ |
| id              | UUID         | PK                                      | Article ID               |
| author_id       | UUID         | FK users.id                             | Author                   |
| category_id     | UUID         | FK categories.id, NULL as policy allows | Primary category         |
| cover_media_id  | UUID         | FK media.id, NULL                       | Cover image              |
| title           | VARCHAR(200) | NOT NULL                                | Title                    |
| slug            | VARCHAR(220) | UNIQUE, NOT NULL                        | Article URL              |
| excerpt         | VARCHAR(500) | NULL                                    | Excerpt                  |
| content         | TEXT         | NOT NULL                                | Article content          |
| seo_title       | VARCHAR(200) | NULL                                    | SEO title                |
| seo_description | VARCHAR(320) | NULL                                    | SEO description          |
| status          | VARCHAR(20)  | NOT NULL                                | draft/published/archived |
| published_at    | TIMESTAMPTZ  | NULL                                    | Publication time         |
| created_at      | TIMESTAMPTZ  | NOT NULL                                | Creation time            |
| updated_at      | TIMESTAMPTZ  | NOT NULL                                | Last update time         |
| deleted_at      | TIMESTAMPTZ  | NULL                                    | Soft-delete timestamp    |

Rules:

- `slug` must be unique.
- Restrict `status` with a CHECK constraint.
- Published articles must have a `published_at` value.
- Public queries must filter for published status, `published_at <= now()`, and `deleted_at IS NULL`.
- If a category is deleted, use a `RESTRICT` policy or reassign its articles first; do not silently delete the relationships.

### 3.6 `tags`

| Column     | Type         | Constraints      |
| ---------- | ------------ | ---------------- |
| id         | UUID         | PK               |
| name       | VARCHAR(80)  | UNIQUE, NOT NULL |
| slug       | VARCHAR(100) | UNIQUE, NOT NULL |
| created_at | TIMESTAMPTZ  | NOT NULL         |

### 3.7 `article_tags`

| Column     | Type        | Constraints    |
| ---------- | ----------- | -------------- |
| article_id | UUID        | FK articles.id |
| tag_id     | UUID        | FK tags.id     |
| created_at | TIMESTAMPTZ | NOT NULL       |

Composite primary key: `(article_id, tag_id)`.

### 3.8 `media`

| Column        | Type         | Constraints      | Description               |
| ------------- | ------------ | ---------------- | ------------------------- |
| id            | UUID         | PK               | Media ID                  |
| uploaded_by   | UUID         | FK users.id      | Uploader                  |
| original_name | VARCHAR(255) | NOT NULL         | Original name for display |
| object_key    | VARCHAR(500) | UNIQUE, NOT NULL | Storage key               |
| mime_type     | VARCHAR(100) | NOT NULL         | Verified MIME type        |
| size_bytes    | BIGINT       | NOT NULL         | File size                 |
| alt_text      | VARCHAR(300) | NULL             | Image description         |
| width         | INTEGER      | NULL             | Image width               |
| height        | INTEGER      | NULL             | Image height              |
| created_at    | TIMESTAMPTZ  | NOT NULL         | Upload time               |

### 3.9 `contacts`

| Column     | Type         | Constraints            | Description        |
| ---------- | ------------ | ---------------------- | ------------------ |
| id         | UUID         | PK                     | Message ID         |
| name       | VARCHAR(120) | NOT NULL               | Sender name        |
| email      | VARCHAR(255) | NOT NULL               | Sender email       |
| subject    | VARCHAR(180) | NOT NULL               | Subject            |
| message    | TEXT         | NOT NULL               | Message body       |
| status     | VARCHAR(20)  | NOT NULL DEFAULT 'new' | new/read/archived  |
| created_at | TIMESTAMPTZ  | NOT NULL               | Received time      |
| updated_at | TIMESTAMPTZ  | NOT NULL               | Status update time |

Add rate limiting and spam protection in the API. Do not store unnecessary data.

### 3.10 `sessions`

Stores opaque server-side admin sessions. The browser receives the raw session token only in an HttpOnly cookie; the database stores its SHA-256 hash. The CSRF token hash binds a submitted CSRF token to the session.

| Column          | Type        | Constraints                       |
| --------------- | ----------- | --------------------------------- |
| id              | UUID        | PK                                |
| user_id         | UUID        | FK users.id, ON DELETE CASCADE    |
| token_hash      | BYTEA       | UNIQUE, exactly 32 bytes          |
| csrf_token_hash | BYTEA       | NOT NULL, exactly 32 bytes        |
| expires_at      | TIMESTAMPTZ | NOT NULL, later than created_at   |
| revoked_at      | TIMESTAMPTZ | NULL                              |
| created_at      | TIMESTAMPTZ | NOT NULL                          |

Rotate the session and CSRF tokens at refresh. Revoke the active session on logout. Cookies use `HttpOnly`, `SameSite=Strict`, `Path=/`, and `Secure` in production.

## 4. Index Recommendations

Initial indexes:

- `users(email)` unique.
- `articles(slug)` unique.
- `articles(status, published_at DESC)` for public listings.
- `articles(category_id, status, published_at DESC)`.
- `articles(author_id)`.
- `categories(slug)` unique.
- `tags(slug)` unique.
- `article_tags(tag_id, article_id)`.
- `contacts(status, created_at DESC)`.
- `sessions(user_id, expires_at DESC)`.

For article search:

- Start with PostgreSQL full-text search (`tsvector` + GIN index) for titles, excerpts, and content.
- A simple alternative is `ILIKE` for small datasets, but it can become slow as the data grows.
- Evaluate Indonesian stemming requirements before deciding on the final full-text search configuration.

## 5. Migration Strategy

Use `golang-migrate` with paired migrations:

- `000001_create_users.up.sql`
- `000001_create_users.down.sql`
- `000002_create_roles.up.sql`
- `000002_create_roles.down.sql`
- and so on.

Principles:

- Do not casually edit migrations that have already run in a shared environment.
- Create a new migration for schema changes.
- Test `up` from an empty database.
- Test `down` in development/test when safe.
- Back up before risky production migrations.
- Keep data migrations separate and documented.

## 6. Seed Data

Development seeds may include:

- Role `admin`.
- The `editor` role (if used).
- A few sample categories.
- Sample articles with draft status.

Do not store a commonly known default password in production. Create the initial administrator through a CLI/special seed that requests a secure secret, or through a one-time bootstrap process.

## 7. Data Lifecycle

- Deleted drafts may be soft-deleted according to policy.
- Archived articles are not shown publicly.
- Contact messages can be archived and deleted according to the retention policy.
- Unreferenced media can be queued for cleanup; do not delete a file just because it is not linked to one article without checking for other references.
- Define backups and retention according to operational needs.

## 8. Example Public Query

List published articles:

```sql
SELECT
    a.id,
    a.title,
    a.slug,
    a.excerpt,
    a.published_at,
    c.name AS category_name
FROM articles a
LEFT JOIN categories c ON c.id = a.category_id
WHERE a.status = 'published'
  AND a.published_at <= NOW()
  AND a.deleted_at IS NULL
ORDER BY a.published_at DESC
LIMIT 12 OFFSET 0;
```

## 9. Implementation Notes

- Decide whether `content` is stored as editor-generated HTML or a JSON document. If HTML, sanitize it before rendering. If JSON, define a stable editor and renderer schema.
- Do not use a potentially changing media URL as the only identifier; store the `object_key`.
- Consider a case-insensitive unique constraint for email, such as an index on `lower(email)`.
- Ensure database constraints complement application validation.
