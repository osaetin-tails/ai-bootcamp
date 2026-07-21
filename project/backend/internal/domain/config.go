package domain

import "fmt"

type Config struct {
	MetadataRequirements struct {
		Global []string `json:"global"`
	} `json:"metadata_requirements"`
	DocumentTypes map[string]DocumentType `json:"document_types"`
}

type DocumentType struct {
	Description string                     `json:"description"`
	Fields      map[string]FieldDefinition `json:"fields"`
}

type FieldDefinition struct {
	Type     string   `json:"type"` // "string", "markdown", "enum", "array"
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"` // For enum type
}

// ValidateMetadata checks if a metadata payload satisfies the rules defined in the config.
func (c *Config) ValidateMetadata(docType string, metadata map[string]any) error {
	// 1. Validate docType exists
	dt, exists := c.DocumentTypes[docType]
	if !exists {
		return fmt.Errorf("%w: %s", ErrInvalidDocumentType, docType)
	}

	// 2. Validate global fields
	for _, reqField := range c.MetadataRequirements.Global {
		if _, ok := metadata[reqField]; !ok {
			return fmt.Errorf("%w: %s (global)", ErrMissingField, reqField)
		}
	}

	// 3. Validate specific fields
	for fieldName, fieldDef := range dt.Fields {
		val, ok := metadata[fieldName]
		if !ok {
			if fieldDef.Required {
				return fmt.Errorf("%w: %s", ErrMissingField, fieldName)
			}
			continue // Optional field not present, valid
		}

		// Basic type checking and enum validation
		switch fieldDef.Type {
		case "string", "markdown":
			if _, isString := val.(string); !isString {
				return fmt.Errorf("%w: %s must be a string", ErrInvalidFieldValue, fieldName)
			}
		case "array":
			switch val.(type) {
			case []any, []string:
				// valid array representation
			default:
				return fmt.Errorf("%w: %s must be an array", ErrInvalidFieldValue, fieldName)
			}
		case "enum":
			strVal, isString := val.(string)
			if !isString {
				return fmt.Errorf("%w: %s must be a string (enum)", ErrInvalidFieldValue, fieldName)
			}
			validEnum := false
			for _, opt := range fieldDef.Options {
				if strVal == opt {
					validEnum = true
					break
				}
			}
			if !validEnum {
				return fmt.Errorf("%w: %s has invalid option '%s'", ErrInvalidFieldValue, fieldName, strVal)
			}
		}
	}

	return nil
}
