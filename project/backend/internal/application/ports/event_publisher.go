package ports

import (
	"context"

	"github.com/markdown-kb/backend/internal/domain"
)

// EventPublisher defines the contract for dispatching domain events asynchronously.
type EventPublisher interface {
	Publish(ctx context.Context, events []domain.DomainEvent) error
}
