# Hidropedia — Development Roadmap

> **Version:** 1.0  
> **Approach:** MVP-first, incremental delivery  
> **Estimates:** indicative; adjust according to available time and capacity

## 1. Prinsip Roadmap

- Complete the core flow from database through UI before adding advanced features.
- Prioritize features that make the platform usable end-to-end.
- Each phase must produce a testable outcome.
- Do not add technologies without a real need.
- Document decisions that change during implementation.

## 2. Project Milestones

| Phase | Focus                    | Outcome                               |
| ----- | ------------------------ | ------------------------------------- |
| 0     | Product planning         | Scope and documents agreed upon       |
| 1     | Repository & environment | Frontend/backend running locally      |
| 2     | Database foundation      | Migrations and schema ready           |
| 3     | Backend core             | Authentication and CMS API available  |
| 4     | Public frontend          | Visitors can read and search articles |
| 5     | Admin CMS                | Administrators can manage content     |
| 6     | Quality & security       | Testing and hardening                 |
| 7     | Deployment               | MVP online and monitorable            |

## 3. Phase 0 — Planning and Documentation

### Tasks

- [ ] Review and finalize the PRD.
- [ ] Finalize design tokens and wireframes.
- [ ] Review the modular monolith architecture.
- [ ] Finalize the ERD and relationship rules.
- [ ] Finalize endpoints and response formats.
- [ ] Choose an authentication approach.
- [ ] Choose media storage.
- [ ] Define the MVP scope and deferred features.

### Deliverables

- PRD.md
- DESIGN.md
- SYSTEM_ARCHITECTURE.md
- DATABASE_SCHEMA.md
- API_SPECIFICATION.md
- ROADMAP.md

### Exit criteria

The team/developer understands the MVP scope, and any unresolved critical decisions are documented as assumptions.

## 4. Phase 1 — Repository and Environment Setup

### Tasks

- [ ] Create the repository and branch strategy.
- [ ] Create frontend, backend, infra, and docs directories.
- [ ] Set up Next.js + TypeScript.
- [ ] Set up Tailwind CSS.
- [ ] Set up the Go module and Gin.
- [ ] Set up Air.
- [ ] Set up the Makefile.
- [ ] Set up PostgreSQL through Docker Compose.
- [ ] Create `.env.example`.
- [ ] Add linting and formatting.
- [ ] Add a health endpoint.

### Deliverables

- Frontend runs locally.
- Backend runs locally.
- PostgreSQL is accessible from the backend.
- Development commands are documented.

### Exit criteria

A documented command or set of steps starts the development environment, and the API health check succeeds.

## 5. Phase 2 — Database Foundation

### Tasks

- [ ] Create migrations for users and roles.
- [ ] Create the user_roles migration.
- [ ] Create migrations for categories and tags.
- [ ] Create migrations for articles and article_tags.
- [ ] Create the media migration.
- [ ] Create the contacts migration.
- [ ] Create a refresh_tokens migration if needed.
- [ ] Add foreign keys, unique constraints, and check constraints.
- [ ] Add indexes.
- [ ] Create development seed data.
- [ ] Test migrations against an empty database.

### Deliverables

- PostgreSQL schema.
- Up/down migrations.
- Development seed data.

### Exit criteria

Migrations run in order from an empty database, and the primary constraints work.

## 6. Phase 3 — Backend Core

Recommended implementation order:

### 3.1 Foundation

- [ ] Configuration loader.
- [ ] Database connection and pool.
- [ ] Structured logger.
- [ ] Error response helper.
- [ ] Request ID middleware.
- [ ] CORS middleware.
- [ ] Recovery middleware.
- [ ] Health/readiness endpoint.

### 3.2 Authentication

- [ ] Admin bootstrap process.
- [ ] Password hashing.
- [ ] Login.
- [ ] Refresh/session handling.
- [ ] Logout.
- [ ] Current user endpoint.
- [ ] Authentication middleware.
- [ ] Authorization middleware.

### 3.3 Content API

- [ ] Public article listing.
- [ ] Public article details.
- [ ] Search and pagination.
- [ ] Category endpoints.
- [ ] Tag endpoints.
- [ ] Admin article CRUD.
- [ ] Publish/unpublish.
- [ ] Category CRUD.
- [ ] Tag CRUD.

### 3.4 Media and Contact

- [ ] Media upload validation.
- [ ] Object storage integration.
- [ ] Media listing/deletion rules.
- [ ] Public contact submission.
- [ ] Admin contact inbox.

### Deliverables

- MVP REST API.
- OpenAPI/Swagger documentation.
- Backend unit and integration tests.

### Exit criteria

Core endpoints work, authentication/authorization is tested, and the API does not return drafts to visitors.

## 7. Phase 4 — Public Frontend

### Tasks

- [ ] Set up the global layout and navigation.
- [ ] Implement design tokens.
- [ ] Landing page.
- [ ] About page.
- [ ] Article listing.
- [ ] Article details.
- [ ] Category listing/filter.
- [ ] Search.
- [ ] Pagination.
- [ ] Related articles.
- [ ] Contact form.
- [ ] Dark mode.
- [ ] Responsive states.
- [ ] SEO metadata, sitemap, robots, and canonical URLs.
- [ ] Loading, error, and empty states.

### Deliverables

A public website that can be used without logging in.

### Exit criteria

Visitors can find and read published articles on both desktop and mobile.

## 8. Phase 5 — Admin CMS

### Tasks

- [ ] Admin login page.
- [ ] Protected admin layout.
- [ ] Dashboard overview.
- [ ] Article table and filters.
- [ ] Create/edit article form.
- [ ] Rich text editor.
- [ ] Draft and publish workflow.
- [ ] Article preview.
- [ ] Category management.
- [ ] Tag management.
- [ ] Media library/upload.
- [ ] Contact inbox.
- [ ] Profile/password settings.

### Deliverables

A CMS that allows administrators to manage content without manually changing the database.

### Exit criteria

Administrators can create drafts, preview, publish, edit, and archive articles. All admin actions are protected.

## 9. Phase 6 — Testing, Security, and Quality

### Testing checklist

- [ ] Unit test service.
- [ ] Repository integration test.
- [ ] API integration test.
- [ ] Frontend component test.
- [ ] E2E: admin login.
- [ ] E2E: create and publish article.
- [ ] E2E: visitor reads published article.
- [ ] E2E: visitor cannot read draft.
- [ ] Form validation.
- [ ] Responsive testing.
- [ ] Accessibility review.
- [ ] Migration test.

### Security checklist

- [ ] Password hashing.
- [ ] Login rate limiting.
- [ ] Authorization on every admin endpoint.
- [ ] CORS allowlist.
- [ ] CSRF review if cookie auth is used.
- [ ] XSS sanitization for article content.
- [ ] Upload MIME/size validation.
- [ ] Secure headers.
- [ ] Secrets excluded from Git.
- [ ] Dependency vulnerability review.
- [ ] Backup and restore test.

### Exit criteria

There are no blocking bugs in core flows, important tests pass, and the security checklist has been reviewed.

## 10. Phase 7 — Deployment and Operations

### Tasks

- [ ] Prepare the server and domain.
- [ ] Set up DNS and HTTPS.
- [ ] Set up production environment variables.
- [ ] Build production images.
- [ ] Deploy the frontend and API.
- [ ] Provision private PostgreSQL.
- [ ] Set up object storage.
- [ ] Run production migrations.
- [ ] Create the first administrator using a secure process.
- [ ] Set up database and media backups.
- [ ] Set up log monitoring and uptime checks.
- [ ] Test backup restoration.
- [ ] Test public and admin flows after deployment.

### Deliverables

- Production MVP.
- Deployment guide.
- Backup/restore guide.
- Operational checklist.

### Exit criteria

The website is accessible over HTTPS, administrators can manage articles, visitors can read content, and backup/restore procedures are available.

## 11. Suggested Timeline

Estimate for one developer working incrementally:

| Week   | Focus                                               |
| ------ | --------------------------------------------------- |
| 1      | Planning, design, architecture, ERD, API contract   |
| 2      | Repository, environment, Docker, database migration |
| 3–4    | Backend foundation, auth, article/category/tag API  |
| 5      | Media and contact API                               |
| 6–7    | Public frontend                                     |
| 8–9    | Admin CMS                                           |
| 10     | Testing, security, accessibility, bug fixing        |
| 11     | Deployment, backup, final documentation              |

This timeline is not a fixed commitment. Changes to the design, article editor, and storage can affect the duration.

## 12. Future Roadmap (After MVP)

### Phase 8 — Learning Features

- Learning path.
- Materials by beginner/intermediate/advanced level.
- Learning progress.
- Quizzes and assessments.

### Phase 9 — Knowledge Base

- Plant database.
- Nutrient and growing media guides.
- Cultivation calendar/periods.
- Agricultural glossary.

### Phase 10 — Community

- Public user accounts.
- Bookmark.
- Moderated comments.
- Discussion forums.
- Content reporting.

### Phase 11 — Advanced Platform

- Multi-language.
- Newsletter.
- Article recommendations.
- Content analytics.
- Data or smart farming device integrations, if relevant.

## 13. Prioritization Framework

Use these categories:

- **Must:** required for the MVP to function.
- **Should:** improves the MVP but can be delivered later.
- **Could:** an addition if time allows.
- **Won't now:** intentionally deferred from this phase.

Every new feature must answer:

1. What user problem does it solve?
2. Is it required for the MVP?
3. What is its maintenance cost?
4. Does it add security risk or complexity?
5. What are its completion criteria and how will it be tested?

## 14. Release Checklist

Before marking the MVP as released:

- [ ] All PRD acceptance criteria are met.
- [ ] Production migrations have been tested.
- [ ] Secrets are not in the repository.
- [ ] HTTPS is enabled.
- [ ] Database and media backups are running.
- [ ] Backup restoration has been tested.
- [ ] Error and health monitoring are available.
- [ ] A sitemap and SEO metadata are available.
- [ ] A 404 page and error states are available.
- [ ] The first administrator was created securely.
- [ ] The README and deployment guide have been updated.
