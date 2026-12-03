# Hidropedia — System Architecture

> **Version:** 1.0  
> **Gaya arsitektur:** Modular Monolith  
> **Komunikasi:** REST API over HTTPS  
> **Status:** Proposed architecture

## 1. Purpose

This document describes Hidropedia's system components, each component's responsibilities, communication flows, application structure, and technical decisions for the MVP.

## 2. Architectural Decisions

| Area               | Decision             | Rationale                                           |
| ------------------ | -------------------- | --------------------------------------------------- |
| Frontend           | Next.js + TypeScript | SEO, SSR/SSG, routing, and the React ecosystem      |
| Styling            | Tailwind CSS         | Consistency and faster UI development               |
| Backend            | Go + Gin             | Lightweight, clear, and easy-to-test API            |
| Architecture       | Modular Monolith     | Simple for a single product while remaining modular |
| Database           | PostgreSQL           | Mature relational database                          |
| ORM                | GORM selectively     | Speeds up CRUD; use raw SQL for specialized queries |
| Migration          | golang-migrate       | Records schema changes and makes them repeatable    |
| Development reload | Air                  | Speeds up backend iteration                         |
| Automation         | Makefile             | Consolidates common commands                        |
| Container          | Docker + Compose     | Consistent environments                             |
| API contract       | OpenAPI/Swagger      | API documentation and contract                      |
| Authentication     | Server-side sessions | Revocable opaque session IDs in HttpOnly cookies    |

## 3. High-Level Architecture

```mermaid
flowchart TB
    V[Public Visitor] --> FE[Next.js Web]
    A[Admin] --> FE
    FE -->|HTTPS REST JSON| API[Go + Gin API]

    API --> AUTH[Auth Module]
    API --> CONTENT[Content Module]
    API --> MEDIA[Media Module]
    API --> CONTACT[Contact Module]

    AUTH --> DB[(PostgreSQL)]
    CONTENT --> DB
    CONTACT --> DB
    MEDIA --> DB
    MEDIA --> STORAGE[(S3-compatible Object Storage)]

    FE --> CDN[CDN / Reverse Proxy]
    CDN --> FE
```

In deployment, a reverse proxy/CDN can sit in front of the frontend and API. For local development, Compose runs the required services.

## 4. Component Responsibilities

### 4.1 Next.js frontend

Responsibilities:

- Render public and admin pages.
- Fetch data through the REST API.
- Handle forms and UX validation.
- Display loading, error, and empty states.
- Provide SEO metadata on public pages.
- Manage theme preferences.

The frontend must not be the only layer performing validation. The backend must validate all input again.

### 4.2 Go API

Responsibilities:

- Provide the `/api/v1` REST API.
- Apply business rules.
- Authenticate and authorize administrators.
- Validate requests.
- Access the database through repositories.
- Manage media uploads or signed URLs.
- Produce consistent response and error formats.
- Record application logs.

### 4.3 PostgreSQL

Stores:

- Administrators and roles.
- Articles.
- Categories and tags.
- Media metadata.
- Contact messages.
- Opaque admin sessions and CSRF token hashes.

### 4.4 Object storage

Stores image files. The database stores only metadata and object keys. Use a private bucket with public access through a CDN or controlled URLs, as needed.

### 4.5 Reverse proxy/CDN

- TLS termination.
- Routing to the frontend and API.
- Security headers.
- Request size limits.
- Static asset caching.
- Additional rate limiting, if available.

## 5. Backend Modular Monolith

Modules live in one Go application but have clearly defined responsibilities:

- `auth`: login, refresh, logout, token/session.
- `users`: administrator data and roles.
- `articles`: articles and publication status.
- `categories`: categories.
- `tags`: tags and article relationships.
- `media`: uploads and file metadata.
- `contacts`: visitor messages.
- `health`: readiness/liveness endpoints.

Avoid allowing modules to access each other's tables through scattered logic. Inter-module interactions should use clearly defined services/interfaces.

## 6. Request Flow

```mermaid
sequenceDiagram
    participant Browser
    participant Next as Next.js
    participant API as Gin API
    participant MW as Middleware
    participant SVC as Service
    participant REP as Repository
    participant DB as PostgreSQL

    Browser->>Next: Page request
    Next->>API: GET /api/v1/articles
    API->>MW: CORS, logging, rate limit
    MW->>SVC: Validated request
    SVC->>REP: ListPublishedArticles()
    REP->>DB: SELECT published articles
    DB-->>REP: Rows
    REP-->>SVC: Domain data
    SVC-->>API: Result
    API-->>Next: JSON response
    Next-->>Browser: Render page
```

## 7. Suggested Repository Layout

```text
hidropedia/
├── frontend/
│   ├── app/
│   ├── components/
│   ├── features/
│   ├── lib/
│   ├── hooks/
│   ├── public/
│   ├── styles/
│   ├── tests/
│   ├── Dockerfile
│   └── package.json
│
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── platform/
│   │   │   ├── database/
│   │   │   ├── logger/
│   │   │   └── storage/
│   │   ├── middleware/
│   │   ├── modules/
│   │   │   ├── auth/
│   │   │   ├── users/
│   │   │   ├── articles/
│   │   │   ├── categories/
│   │   │   ├── tags/
│   │   │   ├── media/
│   │   │   └── contacts/
│   │   └── routes/
│   ├── migrations/
│   ├── docs/
│   ├── .air.toml
│   ├── Dockerfile
│   ├── Makefile
│   ├── go.mod
│   └── go.sum
│
├── infra/
│   ├── docker/
│   └── proxy/
├── docs/
│   ├── PRD.md
│   ├── DESIGN.md
│   ├── SYSTEM_ARCHITECTURE.md
│   ├── DATABASE_SCHEMA.md
│   ├── API_SPECIFICATION.md
│   └── ROADMAP.md
├── .env.example
├── compose.yaml
└── README.md
```

This is an initial recommendation. Do not create all directories as empty placeholders; add them as work on each module begins.

## 8. API and Frontend Communication

- Prefix API: `/api/v1`.
- Format: JSON.
- Encoding: UTF-8.
- Transport production: HTTPS.
- Date/time: ISO 8601 in UTC; the frontend displays the local time zone.
- Pagination: `page` and `page_size`, or a cursor when appropriate.
- Errors: use the consistent format defined in API_SPECIFICATION.md.
- CORS: allowlist frontend domains; do not use a wildcard with credentials.

For SEO-sensitive public pages, Next.js can fetch data server-side. Dashboard interactions can use client-side fetching.

## 9. Authentication Architecture

The MVP has administrator accounts only and uses opaque, server-side sessions. The browser receives a cryptographically random session token in an `HttpOnly`, `SameSite=Strict` cookie. Production cookies are `Secure`; local HTTP development uses a non-secure development cookie name. Only a SHA-256 token hash is stored in PostgreSQL.

Session refresh rotates both the session token and its CSRF token. Logout revokes the server-side session. Mutating authenticated requests require a session-bound CSRF token and an allowed origin. Login is rate-limited and validates the request origin. Passwords use Argon2id with parameters at or above the documented OWASP minimum. Do not store authentication tokens in browser storage.

## 10. Media Upload Architecture

Flow:

1. The administrator selects a file.
2. The frontend sends the file to an upload endpoint or requests a signed upload URL.
3. The backend validates the size, MIME type, and file type.
4. The file is stored in object storage.
5. The backend stores media metadata in PostgreSQL.
6. The API returns the metadata and a usable URL.

For a simple MVP, the backend can accept multipart uploads and forward the files to storage. Signed URLs can reduce API load as the system scales.

## 11. Docker Compose Services

Recommended development services:

- `frontend`: Next.js.
- `backend`: Go API.
- `db`: PostgreSQL.
- `adminer` or another database tool: optional and for development only.
- `storage`: Garage one-node S3-compatible service for local development; use a redundant S3-compatible service in production.

Do not expose database ports to the internet in production. Use named volumes for local data. Add health checks and dependency readiness; `depends_on` alone does not always ensure that the database is ready to accept connections.

## 12. Configuration and Environment

Use environment variables for:

- `APP_ENV`
- `API_PORT`
- `DATABASE_URL`
- `FRONTEND_URL`
- `CORS_ALLOWED_ORIGINS`
- `SESSION_TTL`
- `STORAGE_ENDPOINT`
- `STORAGE_REGION`
- `STORAGE_BUCKET`
- `STORAGE_ACCESS_KEY`
- `STORAGE_SECRET_KEY`
- `MEDIA_PUBLIC_BASE_URL`
- `MAX_UPLOAD_SIZE`

Provide an `.env.example` with placeholders. Do not commit `.env` files, credentials, tokens, or private keys. Validate configuration at startup so the application fails fast if required values are missing.

## 13. Observability and Operations

Minimum for the MVP:

- Structured application logs.
- Request ID/correlation ID.
- Log the HTTP method, path, status, and duration.
- Health endpoints: `/health/live` and `/health/ready`.
- Error monitoring/logging.
- Database connection pool metrics, if needed.

Do not log passwords, access tokens, refresh tokens, or full contents of sensitive messages.

## 14. Testing Strategy

- Unit tests: services and validation.
- Repository integration test: PostgreSQL test database.
- API integration tests: status codes, authentication, validation, and pagination.
- Frontend component test: form, navigation, state.
- E2E tests: administrator login and article publishing.
- Migration tests: from an empty database to the latest schema.

## 15. Deployment Topology

Simple example:

- A reverse proxy/CDN receives HTTPS traffic.
- Next.js runs as a web service.
- The Go API runs as a separate service.
- PostgreSQL resides on a private network.
- Object storage holds media.
- Scheduled backups store the database and media.

For an initial deployment, a single VPS may be sufficient if resources and backups are managed properly. Isolate the database from public access and use a firewall.

## 16. Architecture Quality Attributes

| Attribute       | How to achieve it                                                      |
| --------------- | ---------------------------------------------------------------------- |
| Maintainability | Separate modules and clear interfaces                                  |
| Security        | Authentication, RBAC, validation, rate limiting, and secret management |
| Performance     | SSR/caching, pagination, database indexes, and image optimization      |
| Scalability     | Optimize the modular monolith before splitting services                |
| Reliability     | Health checks, backups, migrations, and tests                          |
| SEO             | Server rendering and content metadata                                  |
| Portability     | Docker and environment configuration                                   |

## 17. Decisions to Revisit

- Provider object storage.
- Whether the MVP needs an editor role.
- Whether articles need autosave.
- Whether PostgreSQL full-text search is sufficient for initial search.
- The caching strategy once traffic patterns are known.

Do not add Redis, a message broker, or microservices just because they are available. Add them only when there is a measurable need.
