# 2. Frontend Architecture: SvelteKit and shadcn-svelte

Date: 2026-06-25

## Status

Accepted

## Context

The Markdown Knowledge Base requires a modern, premium, and dynamic frontend to handle document CRUD operations, search, and dynamic form generation driven by a backend `config.json`. The UI must leverage modern aesthetics (similar to Shadcn UI or V0.dev) but be implemented using the Svelte framework and TypeScript to align with architectural preferences and ensure high performance.

## Decision

We will use **SvelteKit** as the frontend framework, utilizing **TypeScript** for type safety. For UI components and styling, we will use **shadcn-svelte** combined with **Tailwind CSS**. 

## Consequences

- **Positive:**
  - Svelte provides a highly reactive, compiler-driven approach that results in smaller bundle sizes and excellent performance.
  - `shadcn-svelte` allows us to leverage premium aesthetics and customizable nature of Shadcn UI while remaining within the Svelte ecosystem.
  - TypeScript ensures type safety, which is crucial when dynamically generating forms based on JSON configurations.
- **Negative:**
  - `shadcn-svelte` requires copy-pasting components into the codebase, which slightly increases the boilerplate compared to a standard npm install library like Flowbite.
  - The ecosystem is smaller than React's, meaning fewer drop-in complex third-party components if advanced features are needed later.
