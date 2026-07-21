package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/markdown-kb/backend/internal/application/services"
	"github.com/markdown-kb/backend/internal/domain"
	"github.com/markdown-kb/backend/internal/presentation/http/handlers"
	"github.com/stretchr/testify/assert"
)

type MockDocRepo struct {
	docs map[string]*domain.Document
}

func (m *MockDocRepo) Save(ctx context.Context, doc *domain.Document) error {
	m.docs[doc.ID] = doc
	return nil
}
func (m *MockDocRepo) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	if d, ok := m.docs[id]; ok {
		return d, nil
	}
	return nil, domain.ErrDocumentNotFound
}
func (m *MockDocRepo) Delete(ctx context.Context, id string) error {
	if _, ok := m.docs[id]; !ok {
		return domain.ErrDocumentNotFound
	}
	delete(m.docs, id)
	return nil
}
func (m *MockDocRepo) List(ctx context.Context) ([]*domain.Document, error) {
	var list []*domain.Document
	for _, d := range m.docs {
		list = append(list, d)
	}
	return list, nil
}

type MockConfigRepo struct {
	config *domain.Config
}

func (m *MockConfigRepo) GetConfig(ctx context.Context) (*domain.Config, error) {
	return m.config, nil
}
func (m *MockConfigRepo) SaveConfig(ctx context.Context, config *domain.Config) error {
	m.config = config
	return nil
}

func setupHandler() *handlers.DocumentHandler {
	docRepo := &MockDocRepo{docs: make(map[string]*domain.Document)}
	config := &domain.Config{
		DocumentTypes: map[string]domain.DocumentType{
			"article": {Fields: map[string]domain.FieldDefinition{"title": {Type: "string", Required: true}}},
		},
	}
	config.MetadataRequirements.Global = []string{"author"}
	configRepo := &MockConfigRepo{config: config}
	
	service := services.NewDocumentService(docRepo, configRepo, nil)
	return handlers.NewDocumentHandler(service)
}

func TestDocumentHandler_Create(t *testing.T) {
	handler := setupHandler()

	reqBody := `{"id":"doc1","type":"article","metadata":{"author":"Alice","title":"My Title"},"content":"# Hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/documents", bytes.NewBufferString(reqBody))
	rr := httptest.NewRecorder()

	handler.Create(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestDocumentHandler_List(t *testing.T) {
	handler := setupHandler()
	
	// Seed one
	reqBody := `{"id":"doc2","type":"article","metadata":{"author":"Alice","title":"T2"},"content":"H"}`
	handler.Create(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/documents", bytes.NewBufferString(reqBody)))

	req := httptest.NewRequest(http.MethodGet, "/api/documents?page=1&limit=10", nil)
	rr := httptest.NewRecorder()

	handler.List(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	
	var resp map[string]any
	json.Unmarshal(rr.Body.Bytes(), &resp)
	
	data := resp["data"].([]any)
	assert.Len(t, data, 1)
	
	meta := resp["meta"].(map[string]any)
	assert.Equal(t, float64(1), meta["page"])
	assert.Equal(t, float64(10), meta["limit"])
	assert.Equal(t, float64(1), meta["total"])
	assert.Equal(t, float64(1), meta["totalPages"])
}

func TestDocumentHandler_Get(t *testing.T) {
	handler := setupHandler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/documents/{id}", handler.Get)

	reqBody := `{"id":"doc3","type":"article","metadata":{"author":"Alice","title":"T3"},"content":"H"}`
	handler.Create(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/api/documents", bytes.NewBufferString(reqBody)))

	req := httptest.NewRequest(http.MethodGet, "/api/documents/doc3", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)
	assert.Equal(t, http.StatusOK, rr.Code)
}
