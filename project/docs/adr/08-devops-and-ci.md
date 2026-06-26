# 8. DevOps, CI/CD, and Development Environment

Date: 2026-06-26

## Status

Accepted

## Context

To ensure consistency across development environments and high code quality before merging to the `main` branch, we need a standardized DevOps setup. The project consists of two independent applications: a Go Backend and a SvelteKit Frontend. We must define how these applications are run locally, how they are tested continuously, and how releases and dependencies are managed.

## Decision

We will implement a containerized, automated DevOps strategy with the following rules:

1. **Independent Environments:**
   - The Backend and Frontend will reside in separate directories.
   - Each directory will contain its own `Dockerfile` (with multi-stage builds for production), `docker-compose.yml`, and `Makefile`.

2. **Makefile Standards:**
   - `make up` will default to **Dev Mode** (utilizing Docker volumes for hot-reloading code changes without rebuilding images).
   - To run the application in production mode, a parameter will be passed (e.g., `make up ENV=prod`), which will trigger the optimized multi-stage build.
   - Standard commands like `make down`, `make test`, and `make lint` will be present in both Makefiles to ensure a uniform developer experience.

3. **Continuous Integration (GitHub Actions):**
   - A CI workflow will trigger on pull requests to the `main` branch.
   - The workflow will run the respective `make test` and `make lint` commands for both applications.
   - Merging will be blocked if any tests fail or if the Backend test coverage falls below the mandatory 98% threshold.

4. **Releases and Dependencies:**
   - **Semantic Release:** Upon merging to `main`, a CI job will automatically generate a new version tag and update the `CHANGELOG.md` based on our `commitlint` (conventional commits) history.
   - **Dependabot:** We will configure Dependabot to automatically open PRs for dependency updates in both the Go and Node.js ecosystems.
   - *Note: We will not automatically deploy or push Docker images to a container registry for this specific project.*

## Consequences

- **Positive:**
  - **Developer Velocity:** Hot-reloading in Docker (`make up`) provides the exactness of containers without the slowdown of rebuilding images on every save.
  - **Isolation:** Keeping the environments and Makefiles independent prevents complex monolithic configurations and respects the strict boundary between the frontend and backend.
  - **Quality Assurance:** Automated CI, Semantic Releases, and Dependabot ensure the codebase remains modern, well-documented, and heavily tested without manual intervention.
- **Negative:**
  - Maintaining separate Docker and Make configurations requires slightly more initial setup compared to a single root `docker-compose` file.
  - Passing parameters to Make (e.g., `make up ENV=prod`) requires developers to remember the flag, though defaulting to Dev Mode covers the vast majority of daily use cases.
