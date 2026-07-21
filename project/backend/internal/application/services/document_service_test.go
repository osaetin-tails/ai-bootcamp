package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/markdown-kb/backend/internal/application/services"
	"github.com/markdown-kb/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

// --- Mocks ---

type MockDocRepo struct {
	docs map[string]*domain.Document
	err  error
}

func NewMockDocRepo() *MockDocRepo {
	return &MockDocRepo{docs: make(map[string]*domain.Document)}
}

func (m *MockDocRepo) Save(ctx context.Context, doc *domain.Document) error {
	if m.err != nil {
		return m.err
	}
	m.docs[doc.ID] = doc
	return nil
}
func (m *MockDocRepo) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	if m.err != nil {
		return nil, m.err
	}
	if d, ok := m.docs[id]; ok {
		return d, nil
	}
	return nil, domain.ErrDocumentNotFound
}
func (m *MockDocRepo) Delete(ctx context.Context, id string) error {
	if m.err != nil {
		return m.err
	}
	if _, ok := m.docs[id]; !ok {
		return domain.ErrDocumentNotFound
	}
	delete(m.docs, id)
	return nil
}
func (m *MockDocRepo) List(ctx context.Context) ([]*domain.Document, error) {
	if m.err != nil {
		return nil, m.err
	}
	var list []*domain.Document
	for _, d := range m.docs {
		list = append(list, d)
	}
	return list, nil
}

type MockConfigRepo struct {
	config *domain.Config
	err    error
}

func (m *MockConfigRepo) GetConfig(ctx context.Context) (*domain.Config, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.config, nil
}

func (m *MockConfigRepo) SaveConfig(ctx context.Context, config *domain.Config) error {
	m.config = config
	return m.err
}

type MockEventPublisher struct {
	events []domain.DomainEvent
}

func (m *MockEventPublisher) Publish(ctx context.Context, events []domain.DomainEvent) error {
	m.events = append(m.events, events...)
	return nil
}

// --- Tests ---

func setup() (*services.DocumentService, *MockDocRepo, *MockEventPublisher) {
	docRepo := NewMockDocRepo()
	
	config := &domain.Config{
		DocumentTypes: map[string]domain.DocumentType{
			"article": {Fields: map[string]domain.FieldDefinition{"title": {Type: "string", Required: true}}},
		},
	}
	config.MetadataRequirements.Global = []string{"author"}
	
	configRepo := &MockConfigRepo{config: config}
	eventPub := &MockEventPublisher{}
	
	service := services.NewDocumentService(docRepo, configRepo, eventPub)
	return service, docRepo, eventPub
}

func TestDocumentService_CreateDocument(t *testing.T) {
	service, _, eventPub := setup()
	ctx := context.Background()

	doc, err := service.CreateDocument(ctx, "doc1", "article", map[string]any{"author": "Alice", "title": "My Title"}, "Hello")
	
	assert.NoError(t, err)
	assert.NotNil(t, doc)
	assert.Equal(t, "doc1", doc.ID)
	assert.Len(t, eventPub.events, 1)
	assert.IsType(t, domain.DocumentCreatedEvent{}, eventPub.events[0])
}

func TestDocumentService_CreateDocument_ValidationFails(t *testing.T) {
	service, _, _ := setup()
	ctx := context.Background()

	_, err := service.CreateDocument(ctx, "doc2", "article", map[string]any{"title": "My Title"}, "Hello") // missing author
	assert.ErrorIs(t, err, domain.ErrMissingField)
}

func TestDocumentService_CreateDocument_AlreadyExists(t *testing.T) {
	service, docRepo, _ := setup()
	ctx := context.Background()

	// Seed one
	docRepo.Save(ctx, &domain.Document{ID: "doc3"})

	_, err := service.CreateDocument(ctx, "doc3", "article", map[string]any{"author": "Alice", "title": "My Title"}, "Hello")
	assert.ErrorIs(t, err, services.ErrDocumentAlreadyExists)
}

func TestDocumentService_UpdateDocument(t *testing.T) {
	service, docRepo, eventPub := setup()
	ctx := context.Background()
	
	docRepo.docs["doc4"] = &domain.Document{ID: "doc4", Type: "article", Metadata: map[string]any{"author": "Old", "title": "Old"}, Content: "Old"}

	doc, err := service.UpdateDocument(ctx, "doc4", map[string]any{"author": "New", "title": "New"}, "New Content")
	
	assert.NoError(t, err)
	assert.Equal(t, "New Content", doc.Content)
	assert.Equal(t, "New", doc.Metadata["author"])
	// 1 event for creation (not fired here since we mocked db) + 1 for update
	assert.Len(t, eventPub.events, 1)
	assert.IsType(t, domain.DocumentUpdatedEvent{}, eventPub.events[0])
}

func TestDocumentService_DeleteDocument(t *testing.T) {
	service, docRepo, eventPub := setup()
	ctx := context.Background()

	docRepo.docs["doc5"] = &domain.Document{ID: "doc5"}

	err := service.DeleteDocument(ctx, "doc5")
	assert.NoError(t, err)
	assert.Empty(t, docRepo.docs)

	assert.Len(t, eventPub.events, 1)
	assert.IsType(t, domain.DocumentDeletedEvent{}, eventPub.events[0])
}

func TestDocumentService_GetAndList(t *testing.T) {
	service, docRepo, _ := setup()
	ctx := context.Background()

	docRepo.docs["doc6"] = &domain.Document{ID: "doc6"}
	
	doc, err := service.GetDocument(ctx, "doc6")
	assert.NoError(t, err)
	assert.NotNil(t, doc)

	docs, err := service.ListDocuments(ctx)
	assert.NoError(t, err)
	assert.Len(t, docs, 1)
}

func TestDocumentService_RepoErrors(t *testing.T) {
	docRepo := NewMockDocRepo()
	docRepo.err = errors.New("db down")
	service := services.NewDocumentService(docRepo, &MockConfigRepo{}, nil)

	_, err := service.GetDocument(context.Background(), "id")
	assert.ErrorContains(t, err, "db down")
	
	_, err = service.ListDocuments(context.Background())
	assert.ErrorContains(t, err, "db down")
	
	err = service.DeleteDocument(context.Background(), "id")
	assert.ErrorContains(t, err, "db down")
}

func TestDocumentService_ConfigError(t *testing.T) {
	docRepo := NewMockDocRepo()
	configRepo := &MockConfigRepo{err: errors.New("config missing")}
	service := services.NewDocumentService(docRepo, configRepo, nil)

	_, err := service.CreateDocument(context.Background(), "id", "article", nil, "")
	assert.ErrorContains(t, err, "config missing")

	// Update requires an existing document
	docRepo.docs["doc_update_err"] = &domain.Document{ID: "doc_update_err"}
	_, err = service.UpdateDocument(context.Background(), "doc_update_err", nil, "")
	assert.ErrorContains(t, err, "config missing")
}
