# Hidropedia — Design Guidelines

> **Version:** 1.0  
> **Status:** Draft visual and UX baseline  
> **Visual direction:** Modern Editorial · Nature · Minimalist

## 1. Design Purpose

Hidropedia's design should feel like a credible, welcoming, modern, and readable educational platform. Its agricultural identity should come through natural colors, plant/agriculture photography, and informative illustrations—not by filling every page with leaf decorations or gradients.

Design priorities:

1. Readability: article content is comfortable to read.
2. Clarity: navigation and information hierarchy are easy to understand.
3. Consistency: public and admin components are consistent.
4. Accessibility: sufficient contrast, keyboard navigation, and touch target sizes.
5. Responsiveness: layouts work from mobile through desktop.

## 2. Design Principles

- **Content first:** articles and educational materials are the primary focus.
- **Calm interface:** avoid excessive decoration, unnecessary animation, and overcrowded cards.
- **Editorial hierarchy:** use typography, whitespace, and image sizes to create hierarchy.
- **Authentic imagery:** prioritize real agricultural photography and relevant images.
- **Functional color:** use colors consistently for status, actions, and feedback.

## 3. Color System

### Light theme

| Token           | Hex       | Usage                                         |
| --------------- | --------- | --------------------------------------------- |
| `primary`       | `#166534` | Primary buttons, active links, brand identity |
| `primary-hover` | `#14532D` | Primary button hover                          |
| `secondary`     | `#15803D` | Secondary accents                             |
| `accent`        | `#84CC16` | Occasional highlights                         |
| `background`    | `#FAFAF7` | Page background                               |
| `surface`       | `#FFFFFF` | Cards, panels, forms                          |
| `surface-muted` | `#F1F5EF` | Secondary areas                               |
| `text`          | `#171717` | Primary text                                  |
| `text-muted`    | `#666666` | Supporting text                               |
| `border`        | `#E5E7EB` | Borders and dividers                          |
| `success`       | `#15803D` | Success status                                |
| `warning`       | `#B45309` | Warnings                                      |
| `danger`        | `#B91C1C` | Errors and destructive actions                |

### Dark theme

| Token           | Hex       | Usage                 |
| --------------- | --------- | --------------------- |
| `background`    | `#111713` | Page background       |
| `surface`       | `#18211B` | Cards and panels      |
| `surface-muted` | `#202B23` | Secondary areas       |
| `primary`       | `#4ADE80` | Primary actions/links |
| `primary-hover` | `#86EFAC` | Hover                 |
| `text`          | `#F3F4F3` | Primary text          |
| `text-muted`    | `#A3ADA5` | Supporting text       |
| `border`        | `#303B33` | Borders               |
| `danger`        | `#F87171` | Errors                |

Do not rely on color alone to communicate status. Include text or an icon.

## 4. Typography

Use no more than two font families:

- **UI/headings:** Geist Sans or Inter.
- **Article body:** Geist Sans, Inter, or a comfortable serif font if appropriate for the editorial direction.

Initial scale:
| Token | Size | Usage |
|---|---:|---|
| Display | 48–64 px | Hero desktop |
| H1 | 36–48 px | Page title |
| H2 | 28–32 px | Section |
| H3 | 20–24 px | Subsection/card |
| Body large | 18 px | Article introduction |
| Body | 16 px | General text |
| Small | 14 px | Metadata |
| Caption | 12 px | Caption |

Article guidelines:

- Aim for a text column width of around 65–75 characters per line.
- Use a body line-height of around 1.65–1.8.
- Provide clear spacing between headings and paragraphs.
- Avoid overly long paragraphs; break them up with subheadings and lists.

## 5. Layout and Spacing

Use a spacing system based on multiples of 4 or 8 px.

| Token      | Value |
| ---------- | ----: |
| `space-1`  |  4 px |
| `space-2`  |  8 px |
| `space-3`  | 12 px |
| `space-4`  | 16 px |
| `space-6`  | 24 px |
| `space-8`  | 32 px |
| `space-12` | 48 px |
| `space-16` | 64 px |
| `space-20` | 80 px |

Layout:

- Desktop container: approximately 1200 px maximum.
- Article reading area: approximately 720–760 px maximum.
- Mobile padding: 16–20 px.
- Tablet padding: 24–32 px.
- Desktop padding: 32–48 px.
- Use a 12-column grid for complex desktop layouts.

## 6. Radius, Borders, and Elevation

- Buttons: 8–10 px radius.
- Inputs: 8 px radius.
- Cards: 12–16 px radius.
- Modals/dialogs: 16 px radius.
- Use thin, neutral borders.
- Use subtle shadows only to elevate elements where needed; do not add shadows to every card.

## 7. Navigation

### Public navigation

- Hidropedia logo/name.
- Home.
- Articles.
- Categories (dropdown or page).
- About.
- Contact.
- Theme toggle.

On mobile, use a drawer or collapsible menu that is easy to navigate by keyboard.

### Admin navigation

- Overview.
- Articles.
- Categories.
- Tags.
- Media.
- Contact messages.
- Settings/Profile.
- Log out.

The admin sidebar can collapse on desktop and become a drawer on mobile.

## 8. Page Design Requirements

### 8.1 Landing Page

Recommended section order:

1. Header and navigation.
2. Hero: a clear value proposition, short description, and CTA to articles.
3. Featured topics/categories.
4. Featured articles.
5. Latest articles.
6. Brief introduction to Hidropedia.
7. CTA to explore learning materials.
8. Footer with navigation, contact, and platform information.

The hero does not need a carousel. One primary message and one relevant visual are more effective.

### 8.2 Article Listing

- Page title and description.
- Search input.
- Category and tag filters.
- Featured article (optional).
- Article grid/list.
- Category, date, title, excerpt, and thumbnail information.
- Pagination.
- Empty state when there are no results.

### 8.3 Article Detail

- Breadcrumb.
- Category.
- Title.
- Excerpt/deck.
- Author and publication/update date.
- Cover image with alt text.
- Article content.
- Table of contents for long articles (optional).
- Sources/references where relevant.
- Related articles.
- Back/share buttons (optional).

### 8.4 About

- Purpose and mission.
- Topic coverage.
- Editorial principles or commitment to information quality.
- Contact information for the platform team.

### 8.5 Contact

- Nama.
- Email.
- Subjek.
- Pesan.
- Brief privacy consent/notice.
- Loading, success, validation error, and server error states.

### 8.6 Admin Dashboard

- Sidebar.
- Header with administrator identity.
- Content summary.
- Latest articles/activity.
- Latest messages.
- Tables with search, filters, pagination, and an empty state.

### 8.7 Article Editor

- Judul.
- Slug.
- Ringkasan.
- Rich text editor.
- Kategori.
- Tag.
- Cover image.
- SEO title and description.
- Status draft/published/archived.
- Preview.
- Save draft and Publish with appropriate confirmation.

## 9. Component Inventory

Base components:

- Button: primary, secondary, outline, ghost, danger.
- Input, textarea, select, checkbox, switch.
- Badge/status label.
- Card.
- Dropdown/menu.
- Dialog/modal.
- Toast/notification.
- Tabs.
- Pagination.
- Breadcrumb.
- Skeleton loader.
- Empty state.
- Error state.
- Confirmation dialog.
- Data table.
- Article card.
- Category chip.
- Theme toggle.

All interactive components should have hover, focus-visible, active, disabled, loading, and error states where relevant.

## 10. Interaction Guidelines

- Use brief, unobtrusive transitions (around 150–200 ms).
- Respect `prefers-reduced-motion`.
- Do not use animation to conceal data delays.
- Provide feedback after save, publish, upload, or delete actions.
- Destructive actions must require confirmation.
- Forms should preserve input when a recoverable error occurs.
- Buttons must have clear labels; avoid ambiguous labels such as “Submit” when “Send message” is clearer.

## 11. Accessibility

- Use semantic HTML: header, nav, main, article, section, footer.
- Give every input a label.
- Make all functionality keyboard-accessible.
- Ensure focus indicators are visible.
- Use descriptive alt text for informative images.
- Use empty alt text for decorative images.
- Target WCAG 2.2 AA text contrast.
- Do not communicate status through color alone.
- Ensure modals manage focus and can be closed using the keyboard.

## 12. Responsive Breakpoints

Initial breakpoints (Tailwind defaults may be used):

- Mobile: below 640 px.
- Tablet: 640–1023 px.
- Desktop: 1024–1279 px.
- Wide desktop: 1280 px and above.

Mobile-first:

- Article grids become a single column.
- The admin sidebar becomes a drawer.
- Filters can become a collapsible panel.
- Admin tables use horizontal scrolling or an alternative layout that remains readable.
- CTAs and touch targets are adequately sized.

## 13. Image and Content Guidelines

- Use images that are genuinely relevant to the topic.
- Define a consistent image ratio for cards (for example, 16:9 or 4:3).
- Use WebP/AVIF if supported by the pipeline.
- Compress images before storage.
- Provide alt text.
- Include the source and license for assets used.
- Do not use misleading stock images or images unrelated to the content.

## 14. Dark Mode Behavior

- Offer Light, Dark, and System options (if straightforward to implement).
- Store the theme preference in local storage or a cookie.
- Avoid flashing the wrong theme on initial page load.
- Ensure images, charts, editors, and third-party components remain readable in both themes.

## 15. Design Definition of Done

Pages are considered ready when:

- They are consistent with the design tokens.
- They are responsive at primary screen sizes.
- They have the required loading, empty, error, and success states.
- Keyboard navigation works.
- Contrast and accessibility labels have been checked.
- There is no unintended horizontal overflow.
- Sample content is not used as production data.
