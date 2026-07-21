# 2. Frontend Architecture: SvelteKit and Plain CSS

Date: 2026-06-25

## Status

Accepted

## Context

The Markdown Knowledge Base requires a modern, premium, and dynamic frontend to handle document CRUD operations, search, and dynamic form generation driven by a backend `config.json`. The UI must be implemented using the Svelte framework and TypeScript to align with architectural preferences and ensure high performance.

## Decision

We will use **SvelteKit** as the frontend framework, utilizing **TypeScript** for type safety. For UI components and styling, we will use **Plain CSS** (no Tailwind, no UI libraries like shadcn-svelte). 

## Consequences

- **Positive:**
  - Svelte provides a highly reactive, compiler-driven approach that results in smaller bundle sizes and excellent performance.
  - Using Plain CSS keeps the project lightweight and avoids external dependencies or massive utility class overhead.
  - TypeScript ensures type safety, which is crucial when dynamically generating forms based on JSON configurations.
- **Negative:**
  - Developing custom components from scratch with Plain CSS takes more effort compared to using pre-built UI component libraries.

