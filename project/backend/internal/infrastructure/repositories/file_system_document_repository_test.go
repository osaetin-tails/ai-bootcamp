package repositories_test

import (
	"context"
	"os"
	"testing"

	"github.com/markdown-kb/backend/internal/domain"
	"github.com/markdown-kb/backend/internal/infrastructure/repositories"
	"github.com/stretchr/testify/assert"
)

func TestFileSystemDocumentRepository_CRUD(t *testing.T) {
	// Use t.TempDir() to enforce isolation
	basePath := t.TempDir()
	repo := repositories.NewFileSystemDocumentRepository(basePath)
	ctx := context.Background()

	// 1. Save
	doc, _, err := domain.NewDocument("my-doc", "article", map[string]any{"author": "Bob"}, "# Content")
	assert.NoError(t, err)

	err = repo.Save(ctx, doc)
	assert.NoError(t, err)

	// 2. GetByID
	fetchedDoc, err := repo.GetByID(ctx, "my-doc")
	assert.NoError(t, err)
	assert.NotNil(t, fetchedDoc)
	assert.Equal(t, "my-doc", fetchedDoc.ID)
	assert.Equal(t, "article", fetchedDoc.Type)
	assert.Equal(t, "# Content", fetchedDoc.Content)
	assert.Equal(t, "Bob", fetchedDoc.Metadata["author"])

	// 3. List
	docs, err := repo.List(ctx)
	assert.NoError(t, err)
	assert.Len(t, docs, 1)

	// 4. Delete
	err = repo.Delete(ctx, "my-doc")
	assert.NoError(t, err)

	// 5. Verify Deletion
	_, err = repo.GetByID(ctx, "my-doc")
	assert.ErrorIs(t, err, domain.ErrDocumentNotFound)

	err = repo.Delete(ctx, "my-doc")
	assert.ErrorIs(t, err, domain.ErrDocumentNotFound) // Ensure idempotent/expected error on double delete
}

func TestFileSystemDocumentRepository_ReadErrors(t *testing.T) {
	basePath := t.TempDir()
	repo := repositories.NewFileSystemDocumentRepository(basePath)
	ctx := context.Background()

	// 1. Missing YAML frontmatter
	os.WriteFile(basePath+"/bad-frontmatter.md", []byte("just text\n"), 0644)
	_, err := repo.GetByID(ctx, "bad-frontmatter")
	assert.ErrorContains(t, err, "missing yaml frontmatter")

	// 2. Invalid frontmatter format (no end block)
	os.WriteFile(basePath+"/no-end.md", []byte("---\nauthor: bob\ncontent missing end block"), 0644)
	_, err = repo.GetByID(ctx, "no-end")
	assert.ErrorContains(t, err, "invalid yaml frontmatter format")

	// 3. Corrupted YAML syntax
	os.WriteFile(basePath+"/bad-yaml.md", []byte("---\n[unclosed array\n---\ncontent"), 0644)
	_, err = repo.GetByID(ctx, "bad-yaml")
	assert.ErrorContains(t, err, "failed to parse metadata")
}

