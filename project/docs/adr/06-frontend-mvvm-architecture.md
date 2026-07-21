# 6. Frontend Structural Architecture: MVVM

Date: 2026-06-26

## Status

Accepted

## Context

While SvelteKit and Plain CSS have been selected as the core frontend technologies, we need a defined pattern for structuring business logic, state management, and file organization to prevent UI components from becoming bloated. Two major architectural patterns were considered: Feature-Sliced Design (FSD) as a macro-architecture and Model-View-ViewModel (MVVM) as a micro-architecture pattern.

## Decision

We will implement the **Model-View-ViewModel (MVVM)** pattern for the SvelteKit frontend, with the following strict structural rules:

1. **1:1 Mapping:** There will be a strict 1:1 mapping between a View (e.g., a `.svelte` page or component) and a ViewModel.
2. **Co-location:** The ViewModel will reside in the exact same directory as its corresponding View, regardless of whether the View is a page route or a shared UI component.
3. **Naming Convention:** ViewModels must adhere strictly to the naming convention `[ViewName]ViewModel.svelte.ts` to fully support Svelte 5 runes.
   - Example: For a view named `DocumentList.svelte`, the ViewModel must be named `DocumentListViewModel.svelte.ts`.
4. **Dependency Injection (DI) & Data Layer:** 
   - A distinct **Data Layer** will be implemented to separate **Clients** (for external fetching, e.g., REST API or LocalStorage) from **Repositories** (which abstract the clients).
   - **Vanilla Constructor Injection** will be used exclusively. Clients are injected into Repositories, and Repositories are injected into ViewModels.
   - A central **Composition Root (`di.ts`)** will wire these dependencies together upon application start.
   - The instantiated ViewModels will be injected into the UI layer using Svelte's **Context API** (`setContext`/`getContext`) to provide them to their 1:1 mapped Views without prop-drilling.

Additionally, to ensure strict adherence to these and other architectural rules, the following development tools will be integrated:
- **Lefthook** for fast git pre-commit hooks.
- **Commitlint** to enforce conventional commits.
- **ESLint & Prettier** for code formatting and standard linting.
- **svelte-check** for strict type-checking in Svelte templates.

## Consequences

- **Positive:**
  - **High Cohesion:** Co-locating the View and ViewModel keeps related code together, making it incredibly easy to navigate the codebase.
  - **Decoupled Logic:** Svelte components remain purely focused on presentation (the View), while all state logic, API calls, and domain handling are encapsulated within testable TypeScript ViewModels.
  - **Predictability:** The strict 1:1 mapping and naming convention (`[ViewName]ViewModel.svelte.ts`) eliminate cognitive overhead when developers need to locate state logic for a specific component.
- **Negative:**
  - Creating a ViewModel for *every* view—even incredibly simple ones—can introduce slight boilerplate, though this is offset by the long-term maintainability gains.
