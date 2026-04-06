package main

import (
	"log"
	"net/http"
	"os"

	"github.com/charlie/lokaia-realestate/backend/internal/handlers"
	"github.com/charlie/lokaia-realestate/backend/internal/middleware"
	"github.com/charlie/lokaia-realestate/backend/internal/models"
)

func main() {
	if err := models.InitDB(); err != nil {
		log.Fatal("Failed to init DB:", err)
	}

	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("POST /api/auth/google", handlers.GoogleLogin)
	mux.HandleFunc("POST /api/auth/dev-login", handlers.DevLogin)

	// Authenticated routes
	authed := http.NewServeMux()
	authed.HandleFunc("GET /api/user/profile", handlers.GetProfile)
	authed.HandleFunc("GET /api/search/history", handlers.SearchHistory)

	// Authenticated + rate limited
	searchMux := http.NewServeMux()
	searchMux.HandleFunc("POST /api/search", handlers.Search)

	// Wire middleware
	mux.Handle("GET /api/user/", middleware.RequireAuth(authed))
	mux.Handle("GET /api/search/", middleware.RequireAuth(authed))
	mux.Handle("POST /api/search", middleware.RequireAuth(middleware.RateLimit(searchMux)))

	// Apply CORS to everything
	handler := middleware.CORS(mux)

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Server failed:", err)
	}
}
