package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/rhousand/go-system-monitor/database"
	"github.com/rhousand/go-system-monitor/handlers"
	"github.com/rhousand/go-system-monitor/middleware"

	"github.com/gorilla/mux"
)

//go:embed static
var staticFiles embed.FS

func main() {
	// Initialize database
	if err := database.InitDB("./system-monitor.db"); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	log.Println("Database initialized successfully")

	// Start metrics collection for historical data
	handlers.StartMetricsCollection()
	log.Println("Metrics collection started (60 second intervals)")

	// Create rate limiters
	// Login endpoint: 5 requests per minute per IP with burst of 10
	loginRateLimiter := middleware.NewRateLimiter(5, 10)
	log.Println("Rate limiting enabled: 5 login attempts per minute per IP")

	// Create router
	r := mux.NewRouter()

	// Apply global middleware to all routes
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.RequestSizeLimit(1048576)) // 1MB limit
	r.Use(middleware.CSRFProtection)

	// Public routes (with rate limiting)
	r.HandleFunc("/api/login", loginRateLimiter.LimitHandler(handlers.Login)).Methods("POST")

	// Auth routes (session-based)
	r.Handle("/api/logout", middleware.SessionAuth(http.HandlerFunc(handlers.Logout))).Methods("POST")
	r.Handle("/api/auth/user", middleware.SessionAuth(http.HandlerFunc(handlers.GetCurrentUser))).Methods("GET")

	// Protected routes (require session authentication)
	r.Handle("/api/system", middleware.SessionAuth(http.HandlerFunc(handlers.GetSystemStats))).Methods("GET")
	r.Handle("/api/system/history", middleware.SessionAuth(http.HandlerFunc(handlers.GetSystemHistory))).Methods("GET")
	r.Handle("/api/system/top-cpu", middleware.SessionAuth(http.HandlerFunc(handlers.GetTopCPUProcesses))).Methods("GET")
	r.Handle("/api/system/top-memory", middleware.SessionAuth(http.HandlerFunc(handlers.GetTopMemoryProcesses))).Methods("GET")

	// Admin-only routes (require session + admin)
	r.Handle("/api/users", middleware.RequireSessionAdmin(http.HandlerFunc(handlers.GetUsers))).Methods("GET")
	r.Handle("/api/users", middleware.RequireSessionAdmin(http.HandlerFunc(handlers.CreateUser))).Methods("POST")
	r.Handle("/api/users/{id}", middleware.RequireSessionAdmin(http.HandlerFunc(handlers.DeleteUser))).Methods("DELETE")
	r.Handle("/api/users/{id}/unlock", middleware.RequireSessionAdmin(http.HandlerFunc(handlers.UnlockUser))).Methods("POST")
	r.Handle("/api/users/locked", middleware.RequireSessionAdmin(http.HandlerFunc(handlers.GetLockedUsers))).Methods("GET")

	// Password management routes
	r.Handle("/api/password/change", middleware.SessionAuth(http.HandlerFunc(handlers.ChangePassword))).Methods("POST")
	r.Handle("/api/password/admin-reset", middleware.RequireSessionAdmin(http.HandlerFunc(handlers.AdminResetPassword))).Methods("POST")

	// Serve static files (HTML, CSS, JS) from embedded filesystem
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal("Failed to create sub filesystem:", err)
	}
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Serve index.html for root from embedded filesystem
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexContent, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "Failed to read index.html", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write(indexContent)
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// TLS/HTTPS configuration
	certFile := os.Getenv("TLS_CERT_FILE")
	keyFile := os.Getenv("TLS_KEY_FILE")
	enableTLS := os.Getenv("ENABLE_TLS")

	// Use default certificate paths if TLS is enabled but paths not specified
	if enableTLS == "true" && certFile == "" {
		certFile = "certs/server-cert.pem"
	}
	if enableTLS == "true" && keyFile == "" {
		keyFile = "certs/server-key.pem"
	}

	// Create HTTP server with timeouts
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server with or without TLS
	if enableTLS == "true" && certFile != "" && keyFile != "" {
		log.Printf("Server starting on port %s with HTTPS...", port)
		log.Printf("Access the application at https://localhost:%s", port)
		log.Printf("Using certificate: %s", certFile)
		log.Printf("Using key: %s", keyFile)

		if err := server.ListenAndServeTLS(certFile, keyFile); err != nil {
			log.Fatal("Failed to start HTTPS server:", err)
		}
	} else {
		log.Printf("Server starting on port %s with HTTP...", port)
		log.Printf("Access the application at http://localhost:%s", port)
		log.Println("⚠️  WARNING: Running without TLS/HTTPS - credentials will be transmitted in plaintext")
		log.Println("⚠️  Set ENABLE_TLS=true to enable HTTPS (certificates must be in certs/ directory)")

		if err := server.ListenAndServe(); err != nil {
			log.Fatal("Failed to start HTTP server:", err)
		}
	}
}
