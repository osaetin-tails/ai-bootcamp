package domain_test

import (
	"testing"
	"time"

	"github.com/markdown-kb/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestEvents(t *testing.T) {
	e1 := domain.NewDocumentCreatedEvent("doc1", "article")
	assert.Equal(t, "DocumentCreatedEvent", e1.EventName())
	assert.WithinDuration(t, time.Now(), e1.OccurredAt(), time.Second)
	assert.Equal(t, "doc1", e1.DocumentID)
	assert.Equal(t, "article", e1.Type)

	e2 := domain.NewDocumentUpdatedEvent("doc2", "guide")
	assert.Equal(t, "DocumentUpdatedEvent", e2.EventName())
	assert.WithinDuration(t, time.Now(), e2.OccurredAt(), time.Second)
	assert.Equal(t, "doc2", e2.DocumentID)
	assert.Equal(t, "guide", e2.Type)

	e3 := domain.NewDocumentDeletedEvent("doc3")
	assert.Equal(t, "DocumentDeletedEvent", e3.EventName())
	assert.WithinDuration(t, time.Now(), e3.OccurredAt(), time.Second)
	assert.Equal(t, "doc3", e3.DocumentID)
}

func TestNewDocument_MissingID(t *testing.T) {
	doc, events, err := domain.NewDocument("", "article", map[string]any{}, "# Hello")
	assert.ErrorIs(t, err, domain.ErrMissingField)
	assert.Nil(t, doc)
	assert.Nil(t, events)
}
