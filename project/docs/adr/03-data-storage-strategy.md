# 3. Data Storage Strategy: Markdown with YAML Frontmatter

Date: 2026-06-25

## Status

Accepted

## Context

The project requirements explicitly state that no traditional database can be used. All data must be stored using the file system. We need a way to store both the raw Markdown content and the structured metadata (author, creation date, tags, status, etc.) required by the application's search and filtering capabilities. Two main options were considered: storing metadata in parallel `.json` files, or embedding it directly within the Markdown files using YAML Frontmatter.

## Decision

We will embed document metadata directly at the top of each Markdown file using **YAML Frontmatter**. 

**Storage Location & Segregation:** The Markdown documents managed by the Knowledge Base Application will be stored in a dedicated data directory (e.g., `./data/documents/`). This explicitly separates the application's user-generated data from the project's own meta-documentation (such as the PRD and ADRs located in `project/docs/`), preventing the application from accidentally querying or modifying its own source documentation.

## Consequences

- **Positive:**
  - **Single Source of Truth:** The content and its metadata remain tightly coupled in a single file, making it easier for users to read, edit, and version control manually.
  - **Ecosystem Compatibility:** YAML Frontmatter is a widely adopted standard (used by Hugo, Jekyll, Obsidian, etc.), meaning the documents are highly portable.
  - **Simpler File Management:** CRUD operations only need to manage one file per document rather than synchronizing updates across a `.md` and `.json` file pair.
- **Negative:**
  - **Parsing Overhead:** The backend must parse the YAML block out of the file before it can read the metadata, which is slightly more complex than just reading a pure JSON file.
  - **Search Limitations:** Without a database, performing complex, multi-field searches across thousands of documents may require loading and parsing many files into memory at runtime, potentially impacting performance as the system grows.
