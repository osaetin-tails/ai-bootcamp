package domain

import "time"

// DomainEvent is a marker interface for events in the domain layer.
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
}

// baseEvent provides common functionality for all domain events.
type baseEvent struct {
	occurredAt time.Time
}

func (b baseEvent) OccurredAt() time.Time {
	return b.occurredAt
}

// DocumentCreatedEvent is fired when a new document is successfully created.
type DocumentCreatedEvent struct {
	baseEvent
	DocumentID string
	Type       string
}

func NewDocumentCreatedEvent(docID, docType string) DocumentCreatedEvent {
	return DocumentCreatedEvent{
		baseEvent:  baseEvent{occurredAt: time.Now()},
		DocumentID: docID,
		Type:       docType,
	}
}

func (e DocumentCreatedEvent) EventName() string {
	return "DocumentCreatedEvent"
}

// DocumentUpdatedEvent is fired when an existing document's content or metadata is updated.
type DocumentUpdatedEvent struct {
	baseEvent
	DocumentID string
	Type       string
}

func NewDocumentUpdatedEvent(docID, docType string) DocumentUpdatedEvent {
	return DocumentUpdatedEvent{
		baseEvent:  baseEvent{occurredAt: time.Now()},
		DocumentID: docID,
		Type:       docType,
	}
}

func (e DocumentUpdatedEvent) EventName() string {
	return "DocumentUpdatedEvent"
}

// DocumentDeletedEvent is fired when a document is removed.
type DocumentDeletedEvent struct {
	baseEvent
	DocumentID string
}

func NewDocumentDeletedEvent(docID string) DocumentDeletedEvent {
	return DocumentDeletedEvent{
		baseEvent:  baseEvent{occurredAt: time.Now()},
		DocumentID: docID,
	}
}

func (e DocumentDeletedEvent) EventName() string {
	return "DocumentDeletedEvent"
}
