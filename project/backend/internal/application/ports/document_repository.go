package ports

import (
	"context"

	"github.com/markdown-kb/backend/internal/domain"
)

// DocumentRepository defines the contract for persisting and retrieving documents.
type DocumentRepository interface {
	Save(ctx context.Context, doc *domain.Document) error
	GetByID(ctx context.Context, id string) (*domain.Document, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*domain.Document, error)
}
