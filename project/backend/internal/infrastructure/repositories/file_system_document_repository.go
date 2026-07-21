package repositories

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/markdown-kb/backend/internal/domain"
	"gopkg.in/yaml.v3"
)

// FileSystemDocumentRepository implements DocumentRepository using local disk.
type FileSystemDocumentRepository struct {
	basePath string
}

func NewFileSystemDocumentRepository(basePath string) *FileSystemDocumentRepository {
	return &FileSystemDocumentRepository{
		basePath: basePath,
	}
}

func (r *FileSystemDocumentRepository) getFilePath(id string) string {
	return filepath.Join(r.basePath, id+".md")
}

func (r *FileSystemDocumentRepository) Save(ctx context.Context, doc *domain.Document) error {
	// Create directory if not exists
	if err := os.MkdirAll(r.basePath, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Ensure doc.Type is saved into metadata so we know what type it is upon reading
	metadataCopy := make(map[string]any)
	for k, v := range doc.Metadata {
		metadataCopy[k] = v
	}
	metadataCopy["type"] = doc.Type

	metadataBytes, err := yaml.Marshal(metadataCopy)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	var buf bytes.Buffer
	buf.WriteString("---\n")
	buf.Write(metadataBytes)
	buf.WriteString("---\n")
	buf.WriteString(doc.Content)

	filePath := r.getFilePath(doc.ID)
	if err := os.WriteFile(filePath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (r *FileSystemDocumentRepository) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	filePath := r.getFilePath(id)
	content, err := os.ReadFile(filePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, domain.ErrDocumentNotFound
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	doc, err := r.parseMarkdown(id, content)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (r *FileSystemDocumentRepository) parseMarkdown(id string, data []byte) (*domain.Document, error) {
	contentStr := string(data)
	if !strings.HasPrefix(contentStr, "---\n") {
		return nil, errors.New("missing yaml frontmatter")
	}

	parts := strings.SplitN(contentStr, "---\n", 3)
	if len(parts) < 3 {
		return nil, errors.New("invalid yaml frontmatter format")
	}

	var metadata map[string]any
	if err := yaml.Unmarshal([]byte(parts[1]), &metadata); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	// Extract the implicit type field
	docType, _ := metadata["type"].(string)
	delete(metadata, "type") // Remove it from raw metadata so it stays pure

	doc := &domain.Document{
		ID:       id,
		Type:     docType,
		Metadata: metadata,
		Content:  strings.TrimPrefix(parts[2], "\n"),
	}

	return doc, nil
}

func (r *FileSystemDocumentRepository) Delete(ctx context.Context, id string) error {
	filePath := r.getFilePath(id)
	err := os.Remove(filePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return domain.ErrDocumentNotFound
		}
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (r *FileSystemDocumentRepository) List(ctx context.Context) ([]*domain.Document, error) {
	var docs []*domain.Document

	entries, err := os.ReadDir(r.basePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return docs, nil
		}
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		
		id := strings.TrimSuffix(entry.Name(), ".md")
		doc, err := r.GetByID(ctx, id)
		if err == nil { // Skip malformed documents safely
			docs = append(docs, doc)
		}
	}

	return docs, nil
}
