package ports

import (
	"context"

	"github.com/markdown-kb/backend/internal/domain"
)

// ConfigRepository defines the contract for fetching and updating the global configuration schema.
type ConfigRepository interface {
	GetConfig(ctx context.Context) (*domain.Config, error)
	SaveConfig(ctx context.Context, config *domain.Config) error
}
