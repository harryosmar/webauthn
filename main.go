package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/mux"
	"github.com/harryosmar/webauthn/auth"
	"github.com/harryosmar/webauthn/handlers"
	"github.com/harryosmar/webauthn/store"
)

func main() {
	// Get configuration from environment or use defaults
	rpDisplayName := getEnv("RP_DISPLAY_NAME", "WebAuthn Demo")
	rpID := getEnv("RP_ID", "localhost")
	rpOrigin := getEnv("RP_ORIGIN", "http://localhost:8080")
	port := getEnv("PORT", "8080")
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	jwtDuration := 24 * time.Hour // Token valid for 24 hours

	// Initialize WebAuthn
	wconfig := &webauthn.Config{
		RPDisplayName: rpDisplayName,
		RPID:          rpID,
		RPOrigins:     []string{rpOrigin},
	}

	webAuthn, err := webauthn.New(wconfig)
	if err != nil {
		log.Fatalf("Failed to create WebAuthn: %v", err)
	}

	// Initialize stores
	userStore := store.NewUserStore()
	sessionStore := store.NewSessionStore()

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(jwtSecret, jwtDuration)

	// Initialize handlers
	handler := handlers.NewHandler(webAuthn, userStore, sessionStore, jwtManager)

	// Setup router
	r := mux.NewRouter()
	handler.RegisterRoutes(r)

	// Start server
	log.Printf("Starting WebAuthn server on port %s", port)
	log.Printf("RP ID: %s", rpID)
	log.Printf("RP Origin: %s", rpOrigin)
	log.Printf("JWT Token Duration: %v", jwtDuration)
	log.Printf("Open your browser at: %s", rpOrigin)

	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
