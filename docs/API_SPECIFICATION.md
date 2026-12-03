# Hidropedia — API Specification

> **Version:** 1.0  
> **Base path:** `/api/v1`  
> **Style:** REST + JSON  
> **Status:** MVP API contract; OpenAPI source: [`openapi.yaml`](./openapi.yaml)
> **Swagger UI:** `http://localhost:3000/api-docs.html` while the frontend is running.

## 1. Konvensi Umum

Example development base URL: `http://localhost:3000/api/v1`  
Production uses HTTPS.

Headers:

```http
Content-Type: application/json
Accept: application/json
```

For admin endpoints, include authentication credentials according to the final mechanism. If using HttpOnly cookies, mutation requests must follow the defined CSRF protection.

### Response sukses

Example:

```json
{
  "data": {
    "id": "uuid",
    "title": "Understanding Hydroponics"
  },
  "meta": null
}
```

For lists:

```json
{
  "data": [],
  "meta": {
    "page": 1,
    "page_size": 12,
    "total_items": 0,
    "total_pages": 0
  }
}
```

### Response error

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The request is invalid.",
    "details": [
      {
        "field": "email",
        "message": "The email format is invalid."
      }
    ],
    "request_id": "request-id"
  }
}
```

Do not send stack traces, SQL queries, secrets, or internal details to the client.

## 2. HTTP Status Codes

| Status | Usage                                             |
| ------ | ------------------------------------------------- |
| 200    | Request succeeded                                 |
| 201    | Resource created successfully                     |
| 204    | Succeeded with no response body                   |
| 400    | Invalid request                                   |
| 401    | Not authenticated                                 |
| 403    | Permission denied                                 |
| 404    | Resource not found                                |
| 409    | Conflict, such as a duplicate slug                |
| 413    | File too large                                    |
| 415    | Unsupported media type                            |
| 422    | Semantic validation failed (if used consistently) |
| 429    | Rate limit exceeded                               |
| 500    | Internal error                                    |

## 3. Pagination, Filtering, Sorting

List parameters:

- `page`: starts at 1.
- `page_size`: defaults to 12; maximum, for example, 50.
- `q`: search keyword.
- `category`: category slug.
- `tag`: tag slug.
- `sort`: allowed values only, such as `newest` or `oldest`.
- `status`: admin article lists only; `draft`, `published`, or `archived`.

Contoh:
`GET /api/v1/articles?page=1&page_size=12&category=hydroponics&q=lettuce`

The backend must validate and limit pagination parameters. Do not insert raw sort values into SQL.

## 4. Public Endpoints

### 4.1 Health

| Method | Endpoint        | Description                                    |
| ------ | --------------- | ---------------------------------------------- |
| GET    | `/health/live`  | API process is alive                           |
| GET    | `/health/ready` | API is ready to serve; checks key dependencies |

### 4.2 Articles

| Method | Endpoint                  | Description                    |
| ------ | ------------------------- | ------------------------------ |
| GET    | `/articles`               | List published articles        |
| GET    | `/articles/:slug`         | Published article details      |
| GET    | `/articles/featured`      | Featured articles (if enabled) |
| GET    | `/articles/:slug/related` | Related articles               |

Query `GET /articles`:

- `page`
- `page_size`
- `q`
- `category`
- `tag`
- `sort`

Example response:

```json
{
  "data": [
    {
      "id": "uuid",
      "title": "A Beginner's Guide to Hydroponics",
      "slug": "beginners-guide-to-hydroponics",
      "excerpt": "An introduction to hydroponic systems for beginners.",
      "cover_image": {
        "url": "https://cdn.example.com/media/example.webp",
        "alt_text": "Lettuce plants in a hydroponic system"
      },
      "category": {
        "name": "Hydroponics",
        "slug": "hydroponics"
      },
      "published_at": "2026-12-01T08:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "page_size": 12,
    "total_items": 1,
    "total_pages": 1
  }
}
```

Article details include `content`, `author`, `updated_at`, SEO metadata, tags, and sources when available.

**Rule:** public endpoints must not return draft, archived, or soft-deleted articles, or articles whose publication time has not yet arrived.
Public search matches article titles and excerpts. Pagination is capped at 50 items per page. Category and tag detail endpoints return their metadata with a paginated list of published articles.

### 4.3 Categories and Tags

| Method | Endpoint            | Description                                  |
| ------ | ------------------- | -------------------------------------------- |
| GET    | `/categories`       | List public categories                       |
| GET    | `/categories/:slug` | Category details and/or articles in category |
| GET    | `/tags`             | List tags in use                             |
| GET    | `/tags/:slug`       | Articles by tag                              |

### 4.4 About and Contact

| Method | Endpoint       | Description                               |
| ------ | -------------- | ----------------------------------------- |
| GET    | `/pages/about` | About content, if managed through the API |
| POST   | `/contacts`    | Submit a contact message                  |

Request `POST /contacts`:

```json
{
  "name": "Budi",
  "email": "budi@example.com",
  "subject": "Hydroponics question",
  "message": "I would like to learn about materials for beginners."
}
```

Validation:

- Require all fields as specified.
- Limit field lengths.
- Validate the email address.
- Apply rate limiting and spam protection.
- Do not return the sender's personal data beyond confirming receipt.
- The optional `website` field is a honeypot for simple bot filtering; a filled value is accepted without storing a message.
- Apply a limit of 5 submissions per client IP every 15 minutes.

## 5. Authentication Endpoints

| Method | Endpoint        | Description                      |
| ------ | --------------- | -------------------------------- |
| POST   | `/auth/login`   | Administrator login              |
| POST   | `/auth/refresh` | Refresh the session/token        |
| POST   | `/auth/logout`  | Log out and revoke refresh token |
| GET    | `/auth/me`      | Active account information       |

Contoh login request:

```json
{
  "email": "admin@example.com",
  "password": "example-password"
}
```

Login sets an opaque server-side session token in an `HttpOnly`, `SameSite=Strict` cookie. Production also sets `Secure`; the raw session token is never returned in JSON. The response includes the account and a CSRF token, which the frontend sends as `X-CSRF-Token` for authenticated mutation requests. Refresh rotates the session and CSRF cookies. Logout revokes the session and clears both cookies.

Contoh `/auth/me`:

```json
{
  "data": {
    "id": "uuid",
    "name": "Hidropedia Admin",
    "email": "admin@example.com",
    "roles": ["admin"],
    "csrf_token": "opaque-csrf-token"
  }
}
```

Security:

- Failed-login messages must not reveal whether an email address is registered.
- Apply rate limiting.
- Use strong password hashing.
- Limit login attempts.
- Session tokens must be hashed in storage, rotated on refresh, and revoked on logout.
- Login requests must come from a configured allowed origin.
- Authenticated mutation requests require a session-bound CSRF token in `X-CSRF-Token`.
- Store only a hash of the opaque session token in the database.

## 6. Admin Endpoints

All endpoints in this section require authentication and authorization.

### 6.1 Dashboard

| Method | Endpoint           | Description            |
| ------ | ------------------ | ---------------------- |
| GET    | `/admin/dashboard` | CMS summary statistics |

Contoh:

```json
{
  "data": {
    "total_articles": 30,
    "draft_articles": 5,
    "published_articles": 22,
    "archived_articles": 3,
    "total_categories": 6,
    "unread_contacts": 2
  }
}
```

### 6.2 Article Management

| Method | Endpoint                        | Description                                |
| ------ | ------------------------------- | ------------------------------------------ |
| GET    | `/admin/articles`               | All articles, including drafts             |
| POST   | `/admin/articles`               | Create an article                          |
| GET    | `/admin/articles/:id`           | Article details for the editor             |
| PATCH  | `/admin/articles/:id`           | Update an article                          |
| DELETE | `/admin/articles/:id`           | Soft-delete or archive according to policy |
| POST   | `/admin/articles/:id/publish`   | Publish an article                         |
| POST   | `/admin/articles/:id/unpublish` | Return an article to draft                 |
| POST   | `/admin/articles/:id/archive` | Archive an article                         |

Request create/update:

```json
{
  "title": "A Beginner's Guide to Hydroponics",
  "slug": "beginners-guide-to-hydroponics",
  "excerpt": "An introduction to hydroponic systems for beginners.",
  "content": "<p>Article content...</p>",
  "category_id": "category-uuid",
  "tag_ids": ["tag-uuid"],
  "cover_media_id": "media-uuid",
  "seo_title": "A Beginner's Guide to Hydroponics",
  "seo_description": "Learn the basics of hydroponics for beginners."
}
```

Article create/update requests do not set publication status. New articles start as drafts; use the publish/unpublish endpoints to change status. `content` accepts HTML and is sanitized on the server: common editorial elements are retained, unsafe elements and attributes are removed, and links are limited to HTTP, HTTPS, mailto, or relative URLs.

### 6.3 Categories

| Method | Endpoint                | Description                             |
| ------ | ----------------------- | --------------------------------------- |
| GET    | `/admin/categories`     | List categories                         |
| POST   | `/admin/categories`     | Create a category                       |
| GET    | `/admin/categories/:id` | Category details                        |
| PATCH  | `/admin/categories/:id` | Update a category                       |
| DELETE | `/admin/categories/:id` | Delete if no relationships are violated |

Request:

```json
{
  "name": "Hydroponics",
  "slug": "hydroponics",
  "description": "Techniques for growing plants without soil."
}
```

### 6.4 Tags

| Method | Endpoint          | Description  |
| ------ | ----------------- | ------------ |
| GET    | `/admin/tags`     | List tags    |
| POST   | `/admin/tags`     | Create a tag |
| PATCH  | `/admin/tags/:id` | Update a tag |
| DELETE | `/admin/tags/:id` | Delete a tag |

### 6.5 Media

| Method | Endpoint           | Description                          |
| ------ | ------------------ | ------------------------------------ |
| GET    | `/admin/media`     | List media                           |
| POST   | `/admin/media`     | Upload media                         |
| GET    | `/admin/media/:id` | Media details                        |
| DELETE | `/admin/media/:id` | Delete media if it is not referenced |

Uploads use `multipart/form-data`. Configure the file size, MIME type, extension, and image dimension limits.
The upload fields are `file` and optional `alt_text`. The API verifies the image bytes and accepts JPEG, PNG, and WebP up to `MAX_UPLOAD_SIZE` (5 MiB by default), 8,000 pixels per side, and 40 megapixels. It generates the object key and serves public media through `GET /api/v1/media/:id`; storage keys are never exposed. Media deletion returns `409 MEDIA_IN_USE` while any article references the item.

### 6.6 Contact Inbox

| Method | Endpoint              | Description                          |
| ------ | --------------------- | ------------------------------------ |
| GET    | `/admin/contacts`     | List messages                        |
| GET    | `/admin/contacts/:id` | Message details                      |
| PATCH  | `/admin/contacts/:id` | Update status                        |
| DELETE | `/admin/contacts/:id` | Delete a message according to policy |

Contact inbox listings accept `page`, `page_size`, and `status` (`new`, `read`, or `archived`). `PATCH` accepts `{"status":"read"}` to update message status.

## 7. Resource and Validation Rules

### Article

- `title`: required, 1–200 characters.
- `slug`: required, URL-safe format, and unique.
- `excerpt`: maximum 500 characters.
- `content`: required; validate according to the editor format.
- `status`: only `draft`, `published`, or `archived`.
- `published_at`: required for published status according to the publication rules.
- `category_id`: must refer to an existing category.
- `tag_ids`: all IDs must be valid.

### Category

- `name`: required, maximum 100 characters.
- `slug`: required and unique.
- `description`: optional.

### Contact

- `name`, `email`, `subject`, and `message`: required and length-limited.
- Validate on the backend even if the frontend has already validated.

## 8. Authorization Matrix

| Resource/action         | Visitor |           Admin |
| ----------------------- | ------: | --------------: |
| Read published articles |     Yes |             Yes |
| Read drafts             |      No |             Yes |
| Search public articles  |     Yes |             Yes |
| Submit contact message  |     Yes |             Yes |
| Manage articles         |      No |             Yes |
| Manage categories/tags  |      No |             Yes |
| Upload media            |      No |             Yes |
| View contact inbox      |      No |             Yes |
| Manage admin accounts   |      No | Per permissions |

## 9. Error Codes

| Code                     | Meaning                     |
| ------------------------ | --------------------------- |
| `VALIDATION_ERROR`       | Invalid input               |
| `UNAUTHENTICATED`        | Not logged in               |
| `FORBIDDEN`              | Permission denied           |
| `NOT_FOUND`              | Resource not found          |
| `SLUG_ALREADY_EXISTS`    | Slug is already in use      |
| `RESOURCE_IN_USE`        | Resource has dependent content |
| `MEDIA_IN_USE`           | Media is referenced by an article |
| `INVALID_CREDENTIALS`    | Invalid credentials         |
| `FILE_TOO_LARGE`         | File exceeds the size limit |
| `UNSUPPORTED_MEDIA_TYPE` | Unsupported file format     |
| `RATE_LIMITED`           | Too many requests           |
| `CSRF_VALIDATION_FAILED` | Missing or invalid CSRF token  |
| `ORIGIN_DENIED`          | Request origin is not allowed  |
| `CORS_ORIGIN_DENIED`     | CORS preflight origin is denied |
| `INTERNAL_ERROR`         | Internal error              |

## 10. Security Requirements

- Use HTTPS in production.
- Validate all input on the server.
- Use parameterized queries/a secure ORM.
- Sanitize content HTML before displaying it.
- Apply a CORS allowlist.
- Rate-limit login, contact, and upload endpoints.
- Use secure headers.
- If cookies are used for authentication, apply CSRF protection.
- Never return password hashes or raw tokens.
- Limit request body and upload sizes.
- Check authorization on every admin endpoint.
- Store secrets in the environment/a secret manager, not in the repository.

## 11. API Versioning and Compatibility

- All endpoints are under `/api/v1`.
- Breaking changes require a new version or a deprecation strategy.
- Add an OpenAPI spec as a testable source of documentation.
- Payload examples in this document are an initial contract and must be kept in sync with the actual implementation.
