package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/markdown-kb/backend/internal/application/ports"
	"github.com/markdown-kb/backend/internal/domain"
)

var ErrDocumentAlreadyExists = errors.New("document already exists")

// DocumentService orchestrates the retrieval, validation, and persistence of documents.
type DocumentService struct {
	docRepo        ports.DocumentRepository
	configRepo     ports.ConfigRepository
	eventPublisher ports.EventPublisher
}

func NewDocumentService(
	docRepo ports.DocumentRepository,
	configRepo ports.ConfigRepository,
	eventPublisher ports.EventPublisher,
) *DocumentService {
	return &DocumentService{
		docRepo:        docRepo,
		configRepo:     configRepo,
		eventPublisher: eventPublisher,
	}
}

func (s *DocumentService) CreateDocument(ctx context.Context, id, docType string, metadata map[string]any, content string) (*domain.Document, error) {
	_, err := s.docRepo.GetByID(ctx, id)
	if err == nil {
		return nil, ErrDocumentAlreadyExists
	}
	if err != nil && !errors.Is(err, domain.ErrDocumentNotFound) {
		return nil, fmt.Errorf("failed to check existing document: %w", err)
	}

	config, err := s.configRepo.GetConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	if err := config.ValidateMetadata(docType, metadata); err != nil {
		return nil, err
	}

	doc, events, err := domain.NewDocument(id, docType, metadata, content)
	if err != nil {
		return nil, err
	}

	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to save document: %w", err)
	}

	if s.eventPublisher != nil {
		_ = s.eventPublisher.Publish(ctx, events)
	}

	return doc, nil
}

func (s *DocumentService) UpdateDocument(ctx context.Context, id string, metadata map[string]any, content string) (*domain.Document, error) {
	doc, err := s.docRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	config, err := s.configRepo.GetConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	if err := config.ValidateMetadata(doc.Type, metadata); err != nil {
		return nil, err
	}

	events, err := doc.UpdateContent(content, metadata)
	if err != nil {
		return nil, err
	}

	if err := s.docRepo.Save(ctx, doc); err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}

	if s.eventPublisher != nil {
		_ = s.eventPublisher.Publish(ctx, events)
	}

	return doc, nil
}

func (s *DocumentService) GetDocument(ctx context.Context, id string) (*domain.Document, error) {
	return s.docRepo.GetByID(ctx, id)
}

func (s *DocumentService) DeleteDocument(ctx context.Context, id string) error {
	_, err := s.docRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.docRepo.Delete(ctx, id); err != nil {
		return err
	}

	if s.eventPublisher != nil {
		event := domain.NewDocumentDeletedEvent(id)
		_ = s.eventPublisher.Publish(ctx, []domain.DomainEvent{event})
	}

	return nil
}

func (s *DocumentService) ListDocuments(ctx context.Context) ([]*domain.Document, error) {
	return s.docRepo.List(ctx)
}
