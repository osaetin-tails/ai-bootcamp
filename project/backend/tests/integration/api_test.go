package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/markdown-kb/backend/internal/application/services"
	"github.com/markdown-kb/backend/internal/domain"
	"github.com/markdown-kb/backend/internal/infrastructure/repositories"
	internalhttp "github.com/markdown-kb/backend/internal/presentation/http"
	"github.com/markdown-kb/backend/internal/presentation/http/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestServer(t *testing.T) (*httptest.Server, string, string) {
	t.Helper()
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.json")
	docsPath := filepath.Join(tempDir, "documents")
	os.MkdirAll(docsPath, 0755)

	// Create a valid starting config.json
	initialConfig := &domain.Config{
		DocumentTypes: map[string]domain.DocumentType{
			"article": {
				Fields: map[string]domain.FieldDefinition{
					"title": {Type: "string", Required: true},
					"tags":  {Type: "array", Required: false},
				},
			},
		},
	}
	configData, _ := json.MarshalIndent(initialConfig, "", "  ")
	os.WriteFile(configPath, configData, 0644)

	// Wire dependencies WITHOUT MOCKS (True Integration)
	configRepo := repositories.NewFileSystemConfigRepository(configPath)
	docRepo := repositories.NewFileSystemDocumentRepository(docsPath)
	docService := services.NewDocumentService(docRepo, configRepo, nil)

	docHandler := handlers.NewDocumentHandler(docService)
	configHandler := handlers.NewConfigHandler(configRepo)
	router := internalhttp.NewRouter(docHandler, configHandler)

	ts := httptest.NewServer(router)

	return ts, tempDir, docsPath
}

func TestAPI_EndToEnd(t *testing.T) {
	ts, _, docsPath := setupTestServer(t)
	defer ts.Close()

	client := ts.Client()

	// 1. Fetch Config
	resp, err := client.Get(ts.URL + "/api/config")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var conf domain.Config
	json.NewDecoder(resp.Body).Decode(&conf)
	assert.Contains(t, conf.DocumentTypes, "article")

	// 2. Create Document
	reqBody := map[string]any{
		"id":   "test-doc-1",
		"type": "article",
		"metadata": map[string]any{
			"title": "Integration Test Article",
			"tags":  []string{"test", "e2e"},
		},
		"content": "This is an integration test.",
	}
	bodyBytes, _ := json.Marshal(reqBody)
	resp, err = client.Post(ts.URL+"/api/documents", "application/json", bytes.NewBuffer(bodyBytes))
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// Verify file exists on disk
	_, err = os.Stat(filepath.Join(docsPath, "test-doc-1.md"))
	assert.NoError(t, err)

	// 3. Get Document
	resp, err = client.Get(ts.URL + "/api/documents/test-doc-1")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var doc domain.Document
	json.NewDecoder(resp.Body).Decode(&doc)
	assert.Equal(t, "Integration Test Article", doc.Metadata["title"])

	// 4. List Documents (Pagination)
	resp, err = client.Get(ts.URL + "/api/documents?page=1&limit=5")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var listResp struct {
		Data []domain.Document `json:"data"`
		Meta map[string]any    `json:"meta"`
	}
	json.NewDecoder(resp.Body).Decode(&listResp)
	assert.Len(t, listResp.Data, 1)
	assert.Equal(t, float64(1), listResp.Meta["total"])

	// 5. Update Document
	updateBody := map[string]any{
		"metadata": map[string]any{
			"title": "Updated Integration Test Article",
		},
		"content": "Updated content.",
	}
	updateBytes, _ := json.Marshal(updateBody)
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/documents/test-doc-1", bytes.NewBuffer(updateBytes))
	resp, err = client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 6. Delete Document
	req, _ = http.NewRequest(http.MethodDelete, ts.URL+"/api/documents/test-doc-1", nil)
	resp, err = client.Do(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	// 7. Verify deletion via List
	resp, err = client.Get(ts.URL + "/api/documents")
	require.NoError(t, err)
	json.NewDecoder(resp.Body).Decode(&listResp)
	assert.Len(t, listResp.Data, 0)

	// Verify file deleted on disk
	_, err = os.Stat(filepath.Join(docsPath, "test-doc-1.md"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}
