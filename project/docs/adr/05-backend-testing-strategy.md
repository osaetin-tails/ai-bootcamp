# 5. Backend Testing Strategy and Dependency Injection

Date: 2026-06-26

## Status

Accepted

## Context

As part of our Domain-Driven Design (DDD) architecture, we must define how components are instantiated and how the system is tested. DDD heavily relies on decoupling business logic from infrastructure, which naturally leads to the use of Dependency Injection (DI) to pass repository and service interfaces into the Application layer. With this decoupling, we need a clear testing strategy that covers both isolated business logic and end-to-end integration without mocking where inappropriate.

## Decision

We will employ **Dependency Injection (DI)** as a core part of our DDD strategy to inject infrastructure implementations into the application use cases. 

For testing, we will enforce a two-tiered strategy:
1. **Unit Tests:** Will be used strictly to validate business logic within the Domain and Application layers. Dependencies (such as Repositories and Event Publishers) will be mocked to ensure tests run quickly and in isolation.
2. **Integration Tests:** Will be implemented to validate the actual flow of data across boundaries without mocking dependencies. These tests will:
   - Validate actually saving, updating, and querying documents directly from the file system (and eventually a database, should the persistence choice change).
   - Validate the Presentation layer (HTTP handlers) by executing requests that flow through all real integrations the presentation layer relies on.

**Test Coverage Goal:** We will continuously measure and explicitly display test coverage metrics. We enforce a strict minimum requirement of **98% test coverage** across the backend codebase to ensure high reliability and minimize regressions. Tools (e.g., `go test -coverprofile`) will be utilized in our pipeline to generate, track, and display these coverage reports.

## Consequences

- **Positive:**
  - **High Confidence:** Integration tests hitting the actual file system ensure that our infrastructure adapters work correctly in real-world scenarios.
  - **Fast Feedback Loop:** Unit tests with mocked dependencies allow for extremely fast execution when testing complex domain validation rules.
  - **Maintainability:** DI ensures that our use cases remain completely agnostic to whether they are running in a test environment (with mocks) or production (with real file system adapters).
- **Negative:**
  - Integration tests interacting with the file system will be slower to execute than unit tests and will require robust test setup/teardown logic to clean up temporary files or states.
