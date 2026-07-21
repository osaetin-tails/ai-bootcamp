package domain_test

import (
	"testing"

	"github.com/markdown-kb/backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestConfig_ValidateMetadata(t *testing.T) {
	config := domain.Config{
		MetadataRequirements: struct {
			Global []string `json:"global"`
		}{
			Global: []string{"author", "createdAt"},
		},
		DocumentTypes: map[string]domain.DocumentType{
			"guide": {
				Fields: map[string]domain.FieldDefinition{
					"title":      {Type: "string", Required: true},
					"difficulty": {Type: "enum", Required: true, Options: []string{"beginner", "advanced"}},
					"tags":       {Type: "array", Required: false},
				},
			},
		},
	}

	tests := []struct {
		name      string
		docType   string
		metadata  map[string]any
		expectErr error
	}{
		{
			name:    "Valid payload",
			docType: "guide",
			metadata: map[string]any{
				"author":     "Alice",
				"createdAt":  "2023-01-01",
				"title":      "How to code",
				"difficulty": "beginner",
				"tags":       []string{"go", "programming"},
			},
			expectErr: nil,
		},
		{
			name:      "Invalid document type",
			docType:   "unknown",
			metadata:  map[string]any{},
			expectErr: domain.ErrInvalidDocumentType,
		},
		{
			name:    "Missing global field",
			docType: "guide",
			metadata: map[string]any{
				"createdAt":  "2023-01-01",
				"title":      "How to code",
				"difficulty": "beginner",
			},
			expectErr: domain.ErrMissingField,
		},
		{
			name:    "Missing specific required field",
			docType: "guide",
			metadata: map[string]any{
				"author":     "Alice",
				"createdAt":  "2023-01-01",
				// title is missing
				"difficulty": "beginner",
			},
			expectErr: domain.ErrMissingField,
		},
		{
			name:    "Invalid enum value",
			docType: "guide",
			metadata: map[string]any{
				"author":     "Alice",
				"createdAt":  "2023-01-01",
				"title":      "How to code",
				"difficulty": "intermediate", // not in options
			},
			expectErr: domain.ErrInvalidFieldValue,
		},
		{
			name:    "Wrong field type (string)",
			docType: "guide",
			metadata: map[string]any{
				"author":     "Alice",
				"createdAt":  "2023-01-01",
				"title":      123, // should be string
				"difficulty": "beginner",
			},
			expectErr: domain.ErrInvalidFieldValue,
		},
		{
			name:    "Wrong field type (array)",
			docType: "guide",
			metadata: map[string]any{
				"author":     "Alice",
				"createdAt":  "2023-01-01",
				"title":      "Title",
				"difficulty": "beginner",
				"tags":       "not-an-array", // should be array
			},
			expectErr: domain.ErrInvalidFieldValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := config.ValidateMetadata(tt.docType, tt.metadata)
			if tt.expectErr == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tt.expectErr)
			}
		})
	}
}
