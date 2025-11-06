package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gorilla/mux"
	"github.com/harryosmar/webauthn/auth"
	"github.com/harryosmar/webauthn/store"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	webAuthn     *webauthn.WebAuthn
	userStore    *store.UserStore
	sessionStore *store.SessionStore
	jwtManager   *auth.JWTManager
}

// NewHandler creates a new handler
func NewHandler(wa *webauthn.WebAuthn, us *store.UserStore, ss *store.SessionStore, jm *auth.JWTManager) *Handler {
	return &Handler{
		webAuthn:     wa,
		userStore:    us,
		sessionStore: ss,
		jwtManager:   jm,
	}
}

// RegisterRoutes registers all HTTP routes
func (h *Handler) RegisterRoutes(r *mux.Router) {
	// Registration endpoints
	r.HandleFunc("/api/register/begin", h.BeginRegistration).Methods("POST")
	r.HandleFunc("/api/register/finish", h.FinishRegistration).Methods("POST")

	// Authentication endpoints
	r.HandleFunc("/api/login/begin", h.BeginLogin).Methods("POST")
	r.HandleFunc("/api/login/finish", h.FinishLogin).Methods("POST")

	// Protected endpoints (require JWT)
	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(auth.JWTMiddleware(h.jwtManager))
	protected.HandleFunc("/user", h.GetCurrentUser).Methods("GET")
	protected.HandleFunc("/refresh", h.RefreshToken).Methods("POST")

	// Logout doesn't need protection (just discards client token)
	r.HandleFunc("/api/logout", h.Logout).Methods("POST")

	// Static files
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))
}

// BeginRegistration starts the registration process
func (h *Handler) BeginRegistration(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}

	// Check if user already exists
	user, err := h.userStore.GetUser(req.Username)
	if err == store.ErrUserNotFound {
		// Create new user
		user, err = h.userStore.CreateUser(req.Username, req.DisplayName)
		if err != nil {
			log.Printf("Error creating user: %v", err)
			http.Error(w, "Failed to create user", http.StatusInternalServerError)
			return
		}
	} else if err != nil {
		log.Printf("Error getting user: %v", err)
		http.Error(w, "Failed to get user", http.StatusInternalServerError)
		return
	}

	// Generate registration options
	options, sessionData, err := h.webAuthn.BeginRegistration(user)
	if err != nil {
		log.Printf("Error beginning registration: %v", err)
		http.Error(w, "Failed to begin registration", http.StatusInternalServerError)
		return
	}

	// Save session data and get session ID
	sessionID, err := h.sessionStore.SaveSession(sessionData)
	if err != nil {
		log.Printf("Error saving session: %v", err)
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	// Return options with session ID (client will send it back)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"publicKey": options.Response,
		"sessionId": sessionID,
		"username":  req.Username,
	})
}

// FinishRegistration completes the registration process
func (h *Handler) FinishRegistration(w http.ResponseWriter, r *http.Request) {
	// Parse request body to get session ID and username
	var req struct {
		SessionID string          `json:"sessionId"`
		Username  string          `json:"username"`
		Credential json.RawMessage `json:"credential"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.SessionID == "" || req.Username == "" {
		http.Error(w, "Session ID and username are required", http.StatusBadRequest)
		return
	}

	// Get user
	user, err := h.userStore.GetUser(req.Username)
	if err != nil {
		log.Printf("Error getting user: %v", err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Get session data
	sessionData, err := h.sessionStore.GetSession(req.SessionID)
	if err != nil {
		log.Printf("Error getting session data: %v", err)
		http.Error(w, "Session not found", http.StatusBadRequest)
		return
	}

	// Finish registration
	credential, err := h.webAuthn.FinishRegistration(user, *sessionData, r)
	if err != nil {
		log.Printf("Error finishing registration: %v", err)
		http.Error(w, "Failed to finish registration", http.StatusBadRequest)
		return
	}

	// Save credential to user
	user.AddCredential(*credential)
	if err := h.userStore.SaveUser(user); err != nil {
		log.Printf("Error saving user: %v", err)
		http.Error(w, "Failed to save credential", http.StatusInternalServerError)
		return
	}

	// Clean up session
	h.sessionStore.DeleteSession(req.SessionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
		"message": "Registration completed successfully",
	})
}

// BeginLogin starts the authentication process
func (h *Handler) BeginLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	// Get user
	user, err := h.userStore.GetUser(req.Username)
	if err != nil {
		log.Printf("Error getting user: %v", err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Check if user has credentials
	if len(user.Credentials) == 0 {
		http.Error(w, "User has no registered credentials", http.StatusBadRequest)
		return
	}

	// Generate login options
	options, sessionData, err := h.webAuthn.BeginLogin(user)
	if err != nil {
		log.Printf("Error beginning login: %v", err)
		http.Error(w, "Failed to begin login", http.StatusInternalServerError)
		return
	}

	// Save session data and get session ID
	sessionID, err := h.sessionStore.SaveSession(sessionData)
	if err != nil {
		log.Printf("Error saving session: %v", err)
		http.Error(w, "Failed to save session", http.StatusInternalServerError)
		return
	}

	// Return options with session ID (client will send it back)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"publicKey": options.Response,
		"sessionId": sessionID,
		"username":  req.Username,
	})
}

// FinishLogin completes the authentication process
func (h *Handler) FinishLogin(w http.ResponseWriter, r *http.Request) {
	// Parse request body to get session ID and username
	var req struct {
		SessionID  string          `json:"sessionId"`
		Username   string          `json:"username"`
		Credential json.RawMessage `json:"credential"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.SessionID == "" || req.Username == "" {
		http.Error(w, "Session ID and username are required", http.StatusBadRequest)
		return
	}

	// Get user
	user, err := h.userStore.GetUser(req.Username)
	if err != nil {
		log.Printf("Error getting user: %v", err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Get session data
	sessionData, err := h.sessionStore.GetSession(req.SessionID)
	if err != nil {
		log.Printf("Error getting session data: %v", err)
		http.Error(w, "Session not found", http.StatusBadRequest)
		return
	}

	// Finish login
	credential, err := h.webAuthn.FinishLogin(user, *sessionData, r)
	if err != nil {
		log.Printf("Error finishing login: %v", err)
		http.Error(w, "Failed to finish login", http.StatusUnauthorized)
		return
	}

	// Update credential (sign count, etc.)
	user.UpdateCredential(*credential)
	if err := h.userStore.SaveUser(user); err != nil {
		log.Printf("Error saving user: %v", err)
		http.Error(w, "Failed to update credential", http.StatusInternalServerError)
		return
	}

	// Clean up WebAuthn session
	h.sessionStore.DeleteSession(req.SessionID)

	// Generate JWT token
	token, err := h.jwtManager.GenerateToken(user.Name, user.DisplayName)
	if err != nil {
		log.Printf("Error generating JWT token: %v", err)
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"message": "Login completed successfully",
		"token": token,
		"user": map[string]string{
			"username":     user.Name,
			"display_name": user.DisplayName,
		},
	})
}

// GetCurrentUser returns the currently authenticated user (JWT protected)
func (h *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	// Get claims from context (set by JWT middleware)
	claims, ok := auth.GetClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user from store
	user, err := h.userStore.GetUser(claims.Username)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"username":     user.Name,
		"display_name": user.DisplayName,
		"credentials":  len(user.Credentials),
	})
}

// RefreshToken generates a new JWT token from an existing valid token
func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	// Get claims from context (set by JWT middleware)
	claims, ok := auth.GetClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Generate new token
	newToken, err := h.jwtManager.GenerateToken(claims.Username, claims.DisplayName)
	if err != nil {
		log.Printf("Error generating refresh token: %v", err)
		http.Error(w, "Failed to refresh token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"token":  newToken,
	})
}

// Logout logs out the current user (client-side token removal)
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// With JWT, logout is handled client-side by removing the token
	// Server doesn't need to do anything (stateless)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Logged out successfully",
	})
}
