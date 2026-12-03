# Coding Standards — Hidropedia

**Version:** 1.0  
**Project:** Hidropedia  
**Purpose:** Maintain clean, modular, readable, and maintainable code.

## 1. File Size Limit

- Maximum 500 lines per source code file.
- Target 100–300 lines per file whenever practical.
- If a file approaches 400 lines, evaluate whether it should be refactored.
- Never exceed 500 lines without explicit justification.
- Line count includes imports, comments, blank lines, and code.

## 2. Single Responsibility Principle

Each file, component, module, and function should have a clear responsibility.

Avoid:

- Multiple unrelated responsibilities in one file.
- Large components containing all business logic.
- Mixing database queries with HTTP handlers.
- Duplicating business logic across modules.

## 3. Frontend Standards

Technology:

- Next.js
- TypeScript
- Tailwind CSS

Rules:

- Use reusable components.
- Separate UI components from business logic.
- Keep page files focused on composition.
- Extract reusable hooks into dedicated files.
- Separate API requests into service modules.
- Define shared types in dedicated type files.
- Avoid unnecessary client components.
- Use Server Components by default when appropriate.

Suggested structure:

```text
src/
├── app/
├── components/
│   ├── ui/
│   ├── layout/
│   └── shared/
├── features/
│   ├── articles/
│   ├── auth/
│   └── dashboard/
├── hooks/
├── lib/
├── services/
├── types/
└── utils/
```

## 4. Backend Standards

Technology:

- Go
- Gin
- GORM
- PostgreSQL

Rules:

- Follow modular architecture.
- Keep HTTP handlers focused on HTTP concerns.
- Separate business logic into services.
- Separate database operations into repositories.
- Use DTOs for request and response structures.
- Implement centralized error handling.
- Avoid oversized interfaces and unnecessary abstractions.
- Keep dependency injection explicit.

Suggested structure:

```text
backend/
├── cmd/
│   └── api/
├── internal/
│   ├── config/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   ├── service/
│   ├── dto/
│   └── routes/
├── migrations/
├── pkg/
├── tests/
├── go.mod
└── Makefile
```

## 5. Function and Component Standards

- Functions should perform one clear task.
- Avoid deeply nested conditions.
- Prefer descriptive naming.
- Extract repeated logic into reusable functions.
- Avoid excessive parameters.
- Components should remain focused and reusable.

## 6. Code Quality

- Follow idiomatic Go and TypeScript conventions.
- Avoid unnecessary dependencies.
- Avoid duplicated code.
- Avoid unused variables, functions, and imports.
- Use meaningful error messages.
- Add comments for complex logic, not obvious code.
- Keep code readable rather than excessively compact.

## 7. Refactoring Rules

When a file approaches the 500-line limit:

1. Identify responsibilities inside the file.
2. Group related logic.
3. Extract independent components, functions, or modules.
4. Update imports and dependencies.
5. Run tests and lint checks.
6. Verify that existing functionality remains unchanged.

Do not split files arbitrarily just to satisfy the line limit.

## 8. Testing Standards

- Write unit tests for business logic.
- Test API handlers and repository behavior.
- Test important frontend components and interactions.
- Run tests after refactoring.
- Keep test files modular as well.

## 9. Final Requirement

Every new or modified source code file must follow these standards.

**Hard limit: 500 lines per source code file.**

Maintainability, readability, and separation of concerns take priority over minimizing the number of files.
