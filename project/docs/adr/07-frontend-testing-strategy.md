# 7. Frontend Testing Strategy

Date: 2026-06-26

## Status

Accepted

## Context

With the SvelteKit and MVVM architecture in place for the frontend, we need a robust testing strategy to ensure reliability. Testing UI components, state management (ViewModels), and integration points can be complex if not standardized. We need to define how unit tests will be written and how we will perform end-to-end (E2E) testing to validate user flows. Furthermore, making real network requests during unit tests leads to flaky tests, while manually mocking `fetch` everywhere leads to heavy boilerplate.

## Decision

We will adopt a multi-tiered frontend testing strategy using the following tools and methodologies:

1. **Unit and Component Testing:**
   - We will write unit tests for all business logic, Views (`.svelte` files), ViewModels (`.ts` files), and individual features/components.
   - **Mock Service Worker (MSW):** Instead of manually mocking `fetch` responses or API clients in our tests, we will use MSW. MSW intercepts network requests at the network level and returns predefined sample data. This allows our unit tests to execute real HTTP calls seamlessly, reducing test boilerplate and increasing confidence that our data-fetching logic is correct.

2. **End-to-End (E2E) Testing:**
   - We will employ **Playwright** for E2E testing.
   - Playwright tests will run against a fully built version of the application to validate critical user flows (e.g., creating, editing, and searching documents) in a real browser environment.

## Consequences

- **Positive:**
  - **High Confidence:** Combining unit tests for granular logic with Playwright E2E tests for full user flows guarantees high application reliability.
  - **Reduced Boilerplate:** Using MSW eliminates the need for complex dependency injection or manual `fetch` mocking in every unit test file.
  - **Realistic Testing:** Because MSW intercepts actual requests, our ViewModels and API clients execute their real logic exactly as they would in production.
- **Negative:**
  - Setting up and maintaining MSW handlers requires upfront effort to ensure the mock data stays in sync with the real backend API responses.
  - Playwright E2E tests are slower to execute than unit tests and will need to be carefully integrated into the CI/CD pipeline to avoid long build times.
