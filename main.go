// Package main is the entry point for Go applications
// Every Go program must have a main package with a main() function
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"interactive-images-api/handlers"
	"interactive-images-api/storage"
)

func main() {
	// Get port from environment variable, default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize storage
	// Swap this for DynamoDBStore or PostgresStore in production
	store := storage.NewMemoryStore()

	// Initialize handlers
	imageHandler := handlers.NewImageHandler(store)

	// Create a new ServeMux (router)
	mux := http.NewServeMux()

	// Register routes - using method checking for Go < 1.22 compatibility
	mux.HandleFunc("/health", healthCheck)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		apiInfo(w, r)
	})

	// Image routes - we'll handle method routing inside the handler
	mux.HandleFunc("/images", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			imageHandler.GetAll(w, r)
		case http.MethodPost:
			imageHandler.Create(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Image by ID routes
	mux.HandleFunc("/images/", func(w http.ResponseWriter, r *http.Request) {
		// Extract ID from path: /images/{id} or /images/{id}/hotspots
		path := strings.TrimPrefix(r.URL.Path, "/images/")
		parts := strings.Split(path, "/")
		id := parts[0]

		if id == "" {
			http.NotFound(w, r)
			return
		}

		// Check if it's the hotspots endpoint
		if len(parts) > 1 && parts[1] == "hotspots" {
			if r.Method == http.MethodPost {
				imageHandler.AddHotspot(w, r, id)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		// Handle image CRUD by ID
		switch r.Method {
		case http.MethodGet:
			imageHandler.GetByID(w, r, id)
		case http.MethodPut:
			imageHandler.Update(w, r, id)
		case http.MethodPatch:
			imageHandler.Patch(w, r, id)
		case http.MethodDelete:
			imageHandler.Delete(w, r, id)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Wrap with logging middleware
	handler := loggingMiddleware(corsMiddleware(mux))

	// Start server
	addr := ":" + port
	fmt.Printf(`
╔═══════════════════════════════════════════════════════════════╗
║     🖼️  Interactive Images API                                ║
║                                                               ║
║     Server running on http://localhost%s                   ║
║                                                               ║
║     Endpoints:                                                ║
║       GET    /              - API info                        ║
║       GET    /health        - Health check                    ║
║       GET    /images        - List all images                 ║
║       POST   /images        - Create new image                ║
║       GET    /images/{id}   - Get image by ID                 ║
║       PUT    /images/{id}   - Update image (full)             ║
║       PATCH  /images/{id}   - Update image (partial)          ║
║       DELETE /images/{id}   - Delete image                    ║
║       POST   /images/{id}/hotspots - Add hotspot to image     ║
║                                                               ║
║     Press Ctrl+C to stop                                      ║
╚═══════════════════════════════════════════════════════════════╝
`, addr)

	// http.ListenAndServe blocks and runs the server
	// log.Fatal logs the error and exits if the server fails
	log.Fatal(http.ListenAndServe(addr, handler))
}

// healthCheck returns server health status
func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","service":"interactive-images-api"}`))
}

// apiInfo returns API information
func apiInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{
		"name": "Interactive Images API",
		"version": "1.0.0",
		"description": "REST API for managing interactive images with hotspots",
		"author": "Saurabh Srivastava",
		"endpoints": {
			"images": "/images",
			"health": "/health"
		}
	}`))
}

// loggingMiddleware logs incoming requests
// Middleware in Go is just a function that wraps an http.Handler
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// corsMiddleware adds CORS headers for frontend access
// Important for when your React/JS frontend calls this API
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from any origin (for development)
		// In production, restrict to specific domains
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
