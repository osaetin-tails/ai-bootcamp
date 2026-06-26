# 4. Backend Architecture: Domain-Driven Design (DDD) and Clean Architecture

Date: 2026-06-26

## Status

Accepted

## Context

The backend requires a solid architectural foundation to manage the complexity of reading JSON configurations, parsing Markdown files with YAML frontmatter, validating dynamic schemas, and providing a fast search experience. While standard Model-View-Controller (MVC) or Layered Architectures are common, they often couple business logic with HTTP routing or data access code, leading to brittle systems that are hard to test and maintain. Furthermore, if the system transitions from file-based storage to a database in the future, highly coupled architectures require significant rewrites.

We evaluated the following architectural patterns:
- **Model-View-Controller (MVC):** Simplifies initial development but often results in "fat controllers" where business logic and HTTP logic are mixed. 
- **Traditional Layered (N-Tier):** Often heavily database-centric, leading to anemic domain models where business logic leaks into service classes.
- **Domain-Driven Design (DDD) with Clean Architecture:** Isolates the core business logic (validation rules, document structures) from external concerns (HTTP handlers, file system I/O). The infrastructure depends on the domain, not vice versa.

## Decision

We will implement **Domain-Driven Design (DDD)** combined with **Clean Architecture** for the Go backend.

### Architectural Components

1. **Domain Layer (Core):**
   - **Entities:** `Document` (Aggregate Root containing metadata and content), `Config` (Aggregate Root representing schema rules).
   - **Value Objects:** `DocumentType`, `MetadataField`.
   - **Domain Services:** `DocumentValidator` to ensure documents conform to configuration rules.
   - **Domain Events:** Events like `DocumentCreatedEvent` or `DocumentUpdatedEvent` will be dispatched to handle side effects (e.g., updating the read-model cache, logging) without coupling the core logic.

2. **Application Layer (Use Cases):**
   - Orchestrates domain objects to fulfill specific requests: `CreateDocumentUseCase`, `UpdateDocumentUseCase`.
   - **Ports (Interfaces):** Defines how the application interacts with external systems, e.g., `DocumentRepository` and `ConfigRepository`.

3. **Infrastructure Layer:**
   - Implements the ports defined in the application layer.
   - **Strict Isolation:** All Markdown and YAML parsing logic resides exclusively here. The Application layer only ever interacts with pure `Document` Go structs.
   - **Data Directory Segregation:** The `DocumentRepository` will read from and write to a dedicated data directory (e.g., `./data/documents/`), ensuring complete isolation from the project's own internal meta-documentation (`project/docs/`).
   - **CQRS Read-Model:** Search functionality will be implemented using Command Query Responsibility Segregation (CQRS). A separate read-model (e.g., an in-memory cache of parsed document metadata) will be updated via domain events to ensure rapid query responses without constantly reading from disk.

4. **Presentation Layer (HTTP):**
   - HTTP Handlers that parse requests, call Use Cases, and format responses.

### Code Example: Port & Use Case Interaction

```go
package application

import "context"

// Port defined in the Application layer
type DocumentRepository interface {
	Save(ctx context.Context, doc *domain.Document) error
	FindByID(ctx context.Context, id string) (*domain.Document, error)
}

// Event publisher port
type EventPublisher interface {
	Publish(ctx context.Context, event domain.Event) error
}

type CreateDocumentUseCase struct {
	repo      DocumentRepository
	publisher EventPublisher
	validator *domain.DocumentValidator
}

func (uc *CreateDocumentUseCase) Execute(ctx context.Context, req CreateReq) error {
	// Create pure domain entity
	doc := domain.NewDocument(req.ID, req.Type, req.Metadata, req.Content)
	
	// Domain validation
	if err := uc.validator.Validate(doc); err != nil {
		return err
	}
	
	// Persist via Infrastructure adapter (e.g., FileSystemDocumentRepository)
	if err := uc.repo.Save(ctx, doc); err != nil {
		return err
	}
	
	// Trigger Domain Event for side effects (e.g., updating Search Read-Model)
	event := domain.NewDocumentCreatedEvent(doc.ID)
	return uc.publisher.Publish(ctx, event)
}
```

## Consequences

- **Positive:**
  - **Highly Testable:** The core domain and application use cases can be unit-tested entirely without touching the file system.
  - **Future-Proof:** Migrating from Markdown files to a database only requires writing a new Infrastructure adapter for `DocumentRepository`; the domain logic remains untouched.
  - **Performant Search:** The CQRS read-model allows us to serve searches from memory, updated asynchronously via domain events, bypassing file I/O bottlenecks.
- **Negative:**
  - **Increased Boilerplate:** DDD introduces more layers, interfaces, and struct mapping (e.g., mapping HTTP requests to Use Case commands, and Domain entities to Infrastructure models).
  - **Eventual Consistency:** The search read-model relies on domain events, meaning search results may be slightly eventually consistent after a document is created.
