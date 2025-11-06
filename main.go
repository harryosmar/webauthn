package main

import (
	"crypto/rand"
	"log"
	"net/http"
	"os"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"github.com/harryosmar/webauthn/handlers"
	"github.com/harryosmar/webauthn/store"
)

func main() {
	// Get configuration from environment or use defaults
	rpDisplayName := getEnv("RP_DISPLAY_NAME", "WebAuthn Demo")
	rpID := getEnv("RP_ID", "localhost")
	rpOrigin := getEnv("RP_ORIGIN", "http://localhost:8080")
	port := getEnv("PORT", "8080")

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

	// Generate random session key
	sessionKey := make([]byte, 32)
	if _, err := rand.Read(sessionKey); err != nil {
		log.Fatalf("Failed to generate session key: %v", err)
	}
	cookieStore := sessions.NewCookieStore(sessionKey)
	cookieStore.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
	}

	// Initialize handlers
	handler := handlers.NewHandler(webAuthn, userStore, sessionStore, cookieStore)

	// Setup router
	r := mux.NewRouter()
	handler.RegisterRoutes(r)

	// Start server
	log.Printf("Starting WebAuthn server on port %s", port)
	log.Printf("RP ID: %s", rpID)
	log.Printf("RP Origin: %s", rpOrigin)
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
