package http

import (
	"net/http"

	"github.com/markdown-kb/backend/internal/presentation/http/handlers"
)

func NewRouter(docHandler *handlers.DocumentHandler, configHandler *handlers.ConfigHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// Documents
	mux.HandleFunc("GET /api/documents", docHandler.List)
	mux.HandleFunc("GET /api/documents/{id}", docHandler.Get)
	mux.HandleFunc("POST /api/documents", docHandler.Create)
	mux.HandleFunc("PUT /api/documents/{id}", docHandler.Update)
	mux.HandleFunc("DELETE /api/documents/{id}", docHandler.Delete)

	// Config
	mux.HandleFunc("GET /api/config", configHandler.Get)
	mux.HandleFunc("PUT /api/config", configHandler.Update)

	return mux
}
