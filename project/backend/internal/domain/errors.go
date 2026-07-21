package domain

import "errors"

var (
	// Config Errors
	ErrInvalidDocumentType = errors.New("invalid document type")
	ErrMissingField        = errors.New("missing required field")
	ErrInvalidFieldValue   = errors.New("invalid field value")

	// Document Errors
	ErrDocumentNotFound = errors.New("document not found")
)
