package repositories_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/markdown-kb/backend/internal/infrastructure/repositories"
	"github.com/stretchr/testify/assert"
)

func TestFileSystemConfigRepository_GetConfig(t *testing.T) {
	basePath := t.TempDir()
	configPath := filepath.Join(basePath, "config.json")
	
	validJSON := `{
		"metadata_requirements": {
			"global": ["author"]
		},
		"document_types": {
			"article": {
				"description": "An article",
				"fields": {
					"title": { "type": "string", "required": true }
				}
			}
		}
	}`
	
	err := os.WriteFile(configPath, []byte(validJSON), 0644)
	assert.NoError(t, err)

	repo := repositories.NewFileSystemConfigRepository(configPath)
	config, err := repo.GetConfig(context.Background())
	
	assert.NoError(t, err)
	assert.NotNil(t, config)
	assert.Contains(t, config.MetadataRequirements.Global, "author")
	assert.Contains(t, config.DocumentTypes, "article")
	assert.Equal(t, "An article", config.DocumentTypes["article"].Description)
	assert.True(t, config.DocumentTypes["article"].Fields["title"].Required)
}

func TestFileSystemConfigRepository_Errors(t *testing.T) {
	basePath := t.TempDir()
	repo := repositories.NewFileSystemConfigRepository(filepath.Join(basePath, "missing.json"))
	
	_, err := repo.GetConfig(context.Background())
	assert.ErrorContains(t, err, "failed to read config file")

	badJsonPath := filepath.Join(basePath, "bad.json")
	os.WriteFile(badJsonPath, []byte("{ bad json "), 0644)
	repo = repositories.NewFileSystemConfigRepository(badJsonPath)

	_, err = repo.GetConfig(context.Background())
	assert.ErrorContains(t, err, "failed to parse config JSON")
}
