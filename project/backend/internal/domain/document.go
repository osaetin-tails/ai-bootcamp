package domain

import (
	"time"
)

// Document represents a Markdown document in the knowledge base.
type Document struct {
	ID        string
	Type      string
	Metadata  map[string]any
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewDocument creates a new valid document and fires a creation event.
func NewDocument(id string, docType string, metadata map[string]any, content string) (*Document, []DomainEvent, error) {
	if id == "" {
		return nil, nil, ErrMissingField
	}
	
	now := time.Now()
	
	// Add global timestamps if not provided (or overwrite them)
	metadata["createdAt"] = now.Format(time.RFC3339)
	metadata["updatedAt"] = now.Format(time.RFC3339)

	doc := &Document{
		ID:        id,
		Type:      docType,
		Metadata:  metadata,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: now,
	}

	event := NewDocumentCreatedEvent(id, docType)
	return doc, []DomainEvent{event}, nil
}

// UpdateContent updates the document's content/metadata and fires an update event.
func (d *Document) UpdateContent(newContent string, updatedMetadata map[string]any) ([]DomainEvent, error) {
	d.Content = newContent
	
	now := time.Now()
	updatedMetadata["updatedAt"] = now.Format(time.RFC3339)
	
	// Ensure we don't lose the original createdAt
	if createdAt, ok := d.Metadata["createdAt"]; ok {
		updatedMetadata["createdAt"] = createdAt
	} else {
		updatedMetadata["createdAt"] = d.CreatedAt.Format(time.RFC3339)
	}

	d.Metadata = updatedMetadata
	d.UpdatedAt = now

	event := NewDocumentUpdatedEvent(d.ID, d.Type)
	return []DomainEvent{event}, nil
}
