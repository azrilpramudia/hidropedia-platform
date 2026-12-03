# Hidropedia — AI Development Instructions

You are working on Hidropedia, a modern agricultural education platform.

## Project Documentation

Before implementing any feature, read the relevant documentation:

- `docs/PRD.md`
- `docs/DESIGN.md`
- `docs/SYSTEM_ARCHITECTURE.md`
- `docs/DATABASE_SCHEMA.md`
- `docs/API_SPECIFICATION.md`
- `docs/ROADMAP.md`
- `docs/CODING_STANDARDS.md`

## Mandatory Coding Rules

1. Never create a source code file exceeding 500 lines.
2. Prefer 100–300 lines per file.
3. Follow Single Responsibility Principle.
4. Use modular and maintainable architecture.
5. Avoid monolithic components, handlers, services, and repositories.
6. Reuse existing utilities and components where appropriate.
7. Follow the established project architecture.
8. Do not introduce unnecessary dependencies.
9. Preserve existing functionality when modifying code.
10. Run relevant tests and lint checks after implementation.

## Development Workflow

Before implementing a feature:

1. Inspect the existing project structure.
2. Understand the existing implementation.
3. Identify the files that need modification.
4. Plan the implementation.
5. Implement changes incrementally.
6. Run tests and validation.
7. Report modified files and implementation details.

## Important

Do not generate excessive code in a single file.

If a file approaches 400 lines, consider refactoring before reaching the 500-line hard limit.

Never split code arbitrarily. Every file must have a clear responsibility.
