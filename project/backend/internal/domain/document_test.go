package domain_test

import (
	"testing"

	"github.com/markdown-kb/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewDocument(t *testing.T) {
	id := "test-doc"
	docType := "article"
	metadata := map[string]any{"author": "Alice"}
	content := "# Hello"

	doc, events, err := domain.NewDocument(id, docType, metadata, content)
	
	assert.NoError(t, err)
	assert.NotNil(t, doc)
	assert.Equal(t, id, doc.ID)
	assert.Equal(t, docType, doc.Type)
	assert.Equal(t, content, doc.Content)
	assert.Contains(t, doc.Metadata, "createdAt")
	assert.Contains(t, doc.Metadata, "updatedAt")

	assert.Len(t, events, 1)
	assert.IsType(t, domain.DocumentCreatedEvent{}, events[0])
	assert.Equal(t, id, events[0].(domain.DocumentCreatedEvent).DocumentID)
}

func TestDocument_UpdateContent(t *testing.T) {
	doc, _, _ := domain.NewDocument("test-doc", "article", map[string]any{"author": "Alice"}, "# Hello")

	newContent := "# Hello Updated"
	newMetadata := map[string]any{"author": "Bob"}

	events, err := doc.UpdateContent(newContent, newMetadata)
	
	assert.NoError(t, err)
	assert.Equal(t, newContent, doc.Content)
	assert.Equal(t, "Bob", doc.Metadata["author"])
	assert.Contains(t, doc.Metadata, "createdAt")
	assert.Contains(t, doc.Metadata, "updatedAt")

	assert.Len(t, events, 1)
	assert.IsType(t, domain.DocumentUpdatedEvent{}, events[0])
}
