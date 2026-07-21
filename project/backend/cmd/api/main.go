package main

import (
	"log"
	"net/http"
	"os"

	internalhttp "github.com/markdown-kb/backend/internal/presentation/http"
	"github.com/markdown-kb/backend/internal/presentation/http/handlers"
	"github.com/markdown-kb/backend/internal/application/services"
	"github.com/markdown-kb/backend/internal/infrastructure/repositories"
)

// In case the frontend expects CORS from a different local port
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Configure Paths (using defaults or environment variables)
	configPath := "../../config.json"
	documentsPath := "../../../data/documents"
	if envPath := os.Getenv("CONFIG_PATH"); envPath != "" {
		configPath = envPath
	}
	if envPath := os.Getenv("DOCUMENTS_PATH"); envPath != "" {
		documentsPath = envPath
	}

	// Ensure directories exist
	os.MkdirAll(documentsPath, 0755)

	// 1. Repositories
	configRepo := repositories.NewFileSystemConfigRepository(configPath)
	docRepo := repositories.NewFileSystemDocumentRepository(documentsPath)

	// 2. Services
	docService := services.NewDocumentService(docRepo, configRepo, nil)

	// 3. Handlers
	docHandler := handlers.NewDocumentHandler(docService)
	configHandler := handlers.NewConfigHandler(configRepo)

	// 4. Router
	router := internalhttp.NewRouter(docHandler, configHandler)

	// 5. Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting backend server on port %s...", port)
	log.Printf("Config path: %s", configPath)
	log.Printf("Documents path: %s", documentsPath)

	// Wrap router with simple permissive CORS for local dev
	if err := http.ListenAndServe(":"+port, withCORS(router)); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
