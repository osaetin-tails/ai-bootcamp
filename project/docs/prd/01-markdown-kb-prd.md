# **Project Requirements Document (PRD)**

## **1. Project Overview**
   - **Project Name:** Markdown Knowledge Base Application
   - **Project ID:** MKBA-001
   - **Date:** 2026-06-25
   - **Version:** 1.0.0

### **1.1 Purpose of the Project**
The purpose of this project is to provide a simple, extensible application for managing a shared knowledge base using Markdown files. It aims to empower teams to author and manage content without relying on a traditional database, leveraging file-based storage and a central configuration.

### **1.2 Project Background**
The team needs a lightweight documentation solution that doesn't require setting up or maintaining a complex database system. By using standard Markdown files and a JSON configuration to drive forms and validation, the system remains portable and easily version-controlled.

### **1.3 Scope of the Project**
   - **In-Scope:**
     - Go-based REST API for document CRUD operations.
     - SvelteKit frontend for UI interaction.
     - Dynamic form generation driven by a central `config.json`.
     - Configuration Management API & Schema Builder UI to dynamically create and edit document types in `config.json`.
     - File-based storage system utilizing YAML frontmatter for metadata.
     - Search and filtering capabilities on documents.
   - **Out-of-Scope:**
     - Traditional Database (SQL/NoSQL) integration.
     - Complex user authentication and authorization.
     - WYSIWYG editor implementation (Markdown only).

---

## **2. Objectives and Goals**
   - **Key Project Objectives:**
     - Deliver a fully functional CRUD application for Markdown documents within 3 days.
     - Maintain strict separation of concerns between the Go backend and Svelte frontend.
     - Ensure the UI is driven dynamically by `config.json`.
   - **Success Criteria:**
     - All core CRUD operations function without a database.
     - UI successfully generates forms matching `config.json` specifications.
     - The application passes all functional unit and component tests.

---

## **3. Functional Requirements**
   - **Backend Requirements:**
     - Read and parse `config.json` to enforce validation rules.
     - Configuration Management API endpoints to dynamically Create, Read, Update, and Delete document types and their schemas, writing changes back to `config.json` and hot-reloading the configuration.
     - API endpoints to Create, Read, Update, and Delete Markdown files.
     - Parse YAML frontmatter to extract and update metadata.
     - Search API to filter documents based on metadata and content.
     - Implement Domain Events (e.g., `DocumentCreatedEvent`) to trigger asynchronous side effects such as logging and updating the search cache.
   - **Frontend Requirements:**
     - Dashboard view listing all documents with filter/search options.
     - Dynamic creation/editing forms generated from the JSON config.
     - Schema Builder UI to allow users to dynamically create new document types.
     - Use `shadcn-svelte` for modern UI components.

---

## **4. Non-Functional Requirements**
   - **Performance:** Fast file read/write operations; API response times under 200ms.
   - **Usability:** Premium, modern UI aesthetic using Shadcn-Svelte.
   - **Maintainability:** Clear code architecture; adherence to Svelte and Go best practices.

---

## **5. Constraints**
   - 3-day development timeline.
   - Strictly no database permitted for the MVP.

---

## **6. Dependencies**
   - Go toolchain.
   - Node.js and npm (for SvelteKit).

---

## **7. Timeline**
   - **Day 1:** Product Analysis & Planning (PRD, ADRs, scaffolding).
   - **Day 2:** Backend Implementation (Go API, File operations, validation).
   - **Day 3:** Frontend Implementation (Svelte UI, Dynamic forms, integration).
