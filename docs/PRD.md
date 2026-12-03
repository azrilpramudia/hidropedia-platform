# Hidropedia — Product Requirements Document (PRD)

> **Version:** 1.0  
> **Status:** Draft for rebuild baseline  
> **Product:** Hidropedia  
> **Type:** Web-based modern agricultural education platform

## 1. Product Summary

Hidropedia is a modern agricultural education platform that provides articles, guides, and practical information about agricultural methods and technologies. It helps the general public, school and university students, and farmers learn about modern agriculture through structured, easy-to-understand content.

For the MVP, Hidropedia focuses on the public content-reading experience and a content management system (CMS) for administrators. Visitors can read articles without creating an account. Accounts are available only to administrators responsible for managing content and platform operations.

## 2. Vision and Goals

### Vision

Become an easily accessible digital knowledge resource for learning about modern agriculture.

### Goals

- Provide structured, easy-to-understand agricultural information.
- Help visitors find articles by category, tag, and keyword.
- Enable administrators to create, edit, publish, and archive content.
- Build a technical foundation that can be extended into a broader learning platform.

### Out of scope for the MVP

- Agricultural product marketplace.
- Direct consultations with experts.
- Community forums or public comments.
- Paid courses and certificates.
- Native mobile application.
- IoT device integration or garden monitoring.

## 3. Target Users

| User                           | Need                                                  |
| ------------------------------ | ----------------------------------------------------- |
| General public                 | Understand modern agricultural concepts and practices |
| School and university students | Find learning materials and references                |
| Farmers and practitioners      | Find cultivation guides and technical insights        |
| Administrator/editor           | Manage articles, categories, tags, and media          |

### Access types

- **Visitor:** no login required; can read public content and send contact messages.
- **Admin:** logs in to manage content and operational data.
- **Editor (optional for future development):** can manage content without access to sensitive admin settings.

The MVP can start with a single `admin` role. The role design should still allow an `editor` role to be added later without major changes.

## 4. Content Coverage

Topics may include:

- Hydroponics.
- Aquaponics.
- Urban farming.
- Smart farming.
- Crop cultivation.
- Nutrients and growing media.
- Agricultural technology and IoT.
- Sustainable agriculture.

Content must be reviewed before publication. Technical information that may affect safety, chemical use, or production outcomes should include sources, context, and an update date.

## 5. Feature Scope

### 5.1 Public Website

| ID     | Feature           | Description                                                                  | Priority |
| ------ | ----------------- | ---------------------------------------------------------------------------- | -------- |
| PUB-01 | Landing page      | Displays an introduction, featured articles, categories, and latest articles | Must     |
| PUB-02 | About             | Explains Hidropedia's purpose, scope, and values                             | Should   |
| PUB-03 | Article listing   | List of published articles                                                   | Must     |
| PUB-04 | Article detail    | Displays article content, author, date, and metadata                         | Must     |
| PUB-05 | Category          | Displays articles by category                                                | Must     |
| PUB-06 | Tag               | Displays articles by tag                                                     | Should   |
| PUB-07 | Search            | Searches articles by title and excerpt                                       | Must     |
| PUB-08 | Pagination        | Splits the article list across multiple pages                                | Must     |
| PUB-09 | Related articles  | Displays related articles                                                    | Should   |
| PUB-10 | Contact           | Form for sending a message to the platform team                              | Should   |
| PUB-11 | Dark mode         | Light and dark themes                                                        | Should   |
| PUB-12 | SEO metadata      | Metadata, canonical URLs, sitemap, and robots directives                     | Must     |
| PUB-13 | Responsive layout | Desktop, tablet, and mobile layouts                                          | Must     |

### 5.2 Admin CMS

| ID     | Fitur               | Deskripsi                                                          | Prioritas |
| ------ | ------------------- | ------------------------------------------------------------------ | --------- |
| ADM-01 | Admin login         | Administrator authentication                                       | Must      |
| ADM-02 | Dashboard           | Summary of article, draft, published, category, and message counts | Should    |
| ADM-03 | Article management  | Create, read, update, and delete/archive articles                  | Must      |
| ADM-04 | Draft/publish       | Manage status and publication time                                 | Must      |
| ADM-05 | Category management | Category CRUD                                                      | Must      |
| ADM-06 | Tag management      | Tag CRUD                                                           | Should    |
| ADM-07 | Media management    | Upload and select article images                                   | Must      |
| ADM-08 | Contact inbox       | View incoming messages and update their status                     | Should    |
| ADM-09 | Admin profile       | Change one's own name and password                                 | Should    |
| ADM-10 | Audit metadata      | Record content creators and modification times                     | Should    |

### 5.3 Outside the MVP

- Public account registration.
- Bookmarks/favorites.
- Learning paths and learning modules.
- Quizzes and assessments.
- Structured plant profiles.
- Communities, comments, and forums.
- Rekomendasi konten personal.
- Automated email notifications.
- Multi-language.

## 6. Primary User Flows

### Visitor reads an article

1. The visitor opens the landing page.
2. The visitor selects an article or category, or performs a search.
3. The system displays articles with `published` status.
4. The visitor opens an article's detail page.
5. The visitor can open a related article or return to the list.

### Admin publishes an article

1. The administrator opens the login page.
2. The administrator enters their credentials.
3. The backend verifies the identity and creates a session/token.
4. The administrator opens the dashboard.
5. The administrator creates an article and enters its title, slug, excerpt, content, category, tags, and image.
6. The administrator saves it as a draft or publishes it.
7. Articles with `published` status appear on the public website.

### Visitor sends a message

1. The visitor opens the Contact page.
2. The visitor enters their name, email, subject, and message.
3. The frontend validates the input.
4. The backend validates it again, applies rate limiting, and stores the message.
5. The administrator can view the message in the CMS inbox.

## 7. Functional Requirements

### Articles

- Every article must have a title, unique slug, content, and status.
- An article may have an excerpt, cover image, category, tags, and author.
- The slug is generated from the title automatically, but can be edited by an administrator.
- Minimum statuses: `draft`, `published`, `archived`.
- An article is publicly accessible only if its status is `published` and its publication time has arrived.
- Updating an article must update `updated_at`.
- Content should be soft-deleted or archived rather than permanently deleted.

### Categories and tags

- Category names and slugs must be unique.
- In the MVP, each article has one primary category.
- An article can have multiple tags.
- A category that is still in use must not be deleted without a reassignment policy or confirmation.

### Media

- Validate files by MIME type and size.
- The MVP supports common image formats: JPEG, PNG, and WebP.
- Generate stored filenames in the system; do not trust user-provided filenames.
- Store file metadata and object keys, not image binaries in the article table.
- Configure an upload size limit.

### Authentication and authorization

- Public registration is not available in the MVP.
- Admin endpoints must require authentication.
- Sensitive endpoints must check roles/permissions.
- Store passwords using Argon2id or bcrypt with secure configuration.
- Tokens/sessions must have an expiration and revocation mechanism.

## 8. Non-Functional Requirements

| Area            | Requirement                                                                                                                          |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Performance     | Optimize public pages for fast loading; use appropriately sized images                                                               |
| SEO             | Readable article URLs, unique metadata, sitemap, canonical URLs, and relevant structured data                                        |
| Accessibility   | Keyboard navigation, sufficient contrast, form labels, and image alt text                                                            |
| Responsive      | Support mobile, tablet, and desktop screens                                                                                          |
| Security        | Server-side validation, parameterized queries, rate limiting, secure headers, and XSS/CSRF protection appropriate to the auth method |
| Reliability     | Handle errors consistently and provide logs for troubleshooting                                                                      |
| Maintainability | Modular backend, API documentation, versioned migrations, and automated tests                                                        |
| Backup          | Backup policies and restore procedures for the database and media                                                                    |
| Privacy         | Contact forms request only necessary data and have a retention policy                                                                |

## 9. MVP Acceptance Criteria

The MVP is ready for testing when:

- Visitors can open the landing page and all primary public pages.
- Visitors can search for articles and filter by category.
- Only published articles appear on public pages.
- Article detail pages have stable slugs and SEO metadata.
- Administrators can log in and log out.
- Administrators can create and edit articles, save drafts, publish, and archive articles.
- Administrators can manage categories, tags, and media.
- The contact form stores valid messages and has basic spam protection.
- Admin endpoints cannot be accessed without authentication and authorization.
- Migrations can be run from an empty database.
- The application can be run using Docker Compose.
- Unit/integration tests for critical flows pass.
- The README explains local setup, environment variables, migrations, and development commands.

## 10. Success Metrics

Initial metrics to monitor:

- Number of published articles.
- Number of active categories.
- Number of article page visits.
- Search queries that return no articles.
- Number of incoming contact messages.
- API response time and error rate.
- Core Web Vitals for public pages.

Set numerical targets once a usage baseline is available rather than choosing them arbitrarily before the platform is running.

## 11. Risks and Mitigations

| Risk                 | Impact                         | Mitigation                                                           |
| -------------------- | ------------------------------ | -------------------------------------------------------------------- |
| Scope creep          | Rebuild is not completed       | Lock the MVP scope and separate future features                      |
| Inconsistent content | Reduced user trust             | Apply an editorial checklist and include references                  |
| Unsafe file uploads  | Security risk                  | Validate MIME type, size, extension, and private storage             |
| Poor SEO             | Articles are difficult to find | Use SSR/metadata, a sitemap, slugs, and high-quality content         |
| Leaked credentials   | Admin account takeover         | Hash passwords, manage secrets, rate-limit, and use MFA if available |
| No backups           | Content loss                   | Back up the database and media, and test restoration                 |

## 12. Assumptions and Decisions

- Product name: Hidropedia.
- Initial content language: Indonesian.
- Target users: the general public, school/university students, farmers, and practitioners.
- Product focus: a modern agricultural education platform built around articles and guides.
- Visitors can read without an account.
- Only administrators log in during the MVP.
- Frontend: Next.js, TypeScript, Tailwind CSS.
- Backend: Go, Gin.
- Database: PostgreSQL.
- Initial deployment uses containers.
- Advanced features will be considered after the MVP is stable.

## 13. Glossary

- **Visitor:** a public user who is not logged in.
- **CMS:** Content Management System used to manage content.
- **Slug:** the part of a URL that represents a content title.
- **Draft:** content that has not been published.
- **Published:** content that is available to the public.
- **RBAC:** Role-Based Access Control.
- **MVP:** Minimum Viable Product, an initial release with core features.
