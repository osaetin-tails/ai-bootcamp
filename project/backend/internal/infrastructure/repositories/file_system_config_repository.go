package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/markdown-kb/backend/internal/domain"
)

// FileSystemConfigRepository implements ConfigRepository by reading a local JSON file.
type FileSystemConfigRepository struct {
	configPath string
}

func NewFileSystemConfigRepository(configPath string) *FileSystemConfigRepository {
	return &FileSystemConfigRepository{configPath: configPath}
}

func (r *FileSystemConfigRepository) GetConfig(ctx context.Context) (*domain.Config, error) {
	data, err := os.ReadFile(r.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config domain.Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config JSON: %w", err)
	}

	return &config, nil
}

func (r *FileSystemConfigRepository) SaveConfig(ctx context.Context, config *domain.Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config JSON: %w", err)
	}

	if err := os.WriteFile(r.configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	return nil
}
