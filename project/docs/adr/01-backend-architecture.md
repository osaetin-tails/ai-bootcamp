# 1. Backend Architecture: Go

Date: 2026-06-25

## Status

Accepted

## Context

We need to build a lightweight REST API to perform file-based CRUD operations for a Markdown Knowledge Base Application. The system must read configuration files (JSON), parse Markdown documents, extract YAML frontmatter, and enforce validation rules. The project has a strict 3-day timeline, necessitating a language and framework that allows for rapid development, simple deployment, and fast file I/O operations without the overhead of heavy enterprise frameworks. Several options including Java, Kotlin, C++, Go, Rust, and Zig were evaluated to ensure the best fit for these constraints.

## Decision

We will use **Go (Golang)** for the backend REST API, utilizing its standard library (`net/http`) or a lightweight router (like `chi` or `gorilla/mux`). We will also use established Go packages for parsing YAML frontmatter and JSON configurations.

## Consequences

- **Positive:**
  - Extremely fast compilation and startup times.
  - Simplified deployment via a single statically compiled binary.
  - Excellent standard library support for HTTP servers and JSON parsing.
  - Lower memory footprint compared to JVM languages (Java/Kotlin).
  - Faster prototyping within the 3-day window compared to Rust or Zig.
- **Negative:**
  - Go's error handling (explicit `if err != nil`) can be verbose.
  - Less expressive functional paradigms compared to Kotlin or Rust.
