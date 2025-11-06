# JWT Authentication Implementation

This document explains the JWT-based stateless authentication implementation in the WebAuthn application.

## Overview

The application uses **JWT (JSON Web Tokens)** for stateless authentication after successful WebAuthn login. This approach provides:

- **Stateless sessions**: No server-side session storage needed
- **Scalability**: Easy to scale horizontally across multiple servers
- **Security**: Cryptographically signed tokens
- **Flexibility**: Tokens can be used across different services

## Architecture

```mermaid
sequenceDiagram
    participant Client
    participant Server
    participant JWT Manager
    participant Protected API

    Client->>Server: WebAuthn Login
    Server->>Server: Verify passkey
    Server->>JWT Manager: Generate token
    JWT Manager->>Server: JWT token
    Server->>Client: Return token + user info
    
    Client->>Client: Store token in localStorage
    
    Client->>Protected API: Request with Authorization header
    Protected API->>JWT Manager: Validate token
    JWT Manager->>Protected API: Claims
    Protected API->>Client: Protected resource
```

## Token Structure

### JWT Claims

```json
{
  "username": "john",
  "display_name": "John Doe",
  "exp": 1699564800,
  "iat": 1699478400,
  "nbf": 1699478400,
  "iss": "webauthn-server"
}
```

- **username**: User's unique identifier
- **display_name**: User's display name
- **exp**: Expiration time (24 hours by default)
- **iat**: Issued at time
- **nbf**: Not before time
- **iss**: Issuer (webauthn-server)

## Implementation Details

### Backend Components

#### 1. JWT Manager (`auth/jwt.go`)

Handles token generation and validation:

```go
type JWTManager struct {
    secretKey     []byte
    tokenDuration time.Duration
}

// Generate a new token
func (m *JWTManager) GenerateToken(username, displayName string) (string, error)

// Validate and parse a token
func (m *JWTManager) ValidateToken(tokenString string) (*Claims, error)

// Refresh an existing token
func (m *JWTManager) RefreshToken(tokenString string) (string, error)
```

#### 2. JWT Middleware (`auth/middleware.go`)

Protects routes by validating JWT tokens:

```go
func JWTMiddleware(jwtManager *JWTManager) func(http.Handler) http.Handler
```

**How it works:**
1. Extracts token from `Authorization: Bearer <token>` header
2. Validates token signature and expiration
3. Adds claims to request context
4. Passes request to protected handler

#### 3. Protected Routes

Routes that require authentication:

```go
protected := r.PathPrefix("/api").Subrouter()
protected.Use(auth.JWTMiddleware(h.jwtManager))
protected.HandleFunc("/user", h.GetCurrentUser).Methods("GET")
protected.HandleFunc("/refresh", h.RefreshToken).Methods("POST")
```

### Frontend Implementation

#### 1. Token Storage

Tokens are stored in browser's `localStorage`:

```javascript
function setToken(token) {
    localStorage.setItem('jwt_token', token);
}

function getToken() {
    return localStorage.getItem('jwt_token');
}

function removeToken() {
    localStorage.removeItem('jwt_token');
}
```

#### 2. Making Authenticated Requests

Include token in Authorization header:

```javascript
const token = getToken();
const response = await fetch('/api/user', {
    headers: {
        'Authorization': `Bearer ${token}`
    }
});
```

#### 3. Token Lifecycle

**On Login:**
```javascript
const result = await finishResponse.json();
setToken(result.token);  // Store token
showDashboard(result.user);
```

**On Logout:**
```javascript
removeToken();  // Remove token from localStorage
showLogin();
```

**On Page Load:**
```javascript
const token = getToken();
if (token) {
    // Try to fetch user info with token
    checkAuth();
}
```

## Authentication Flow

### 1. Login Flow

```
User → WebAuthn Challenge → Passkey Authentication → Server Verification → JWT Token → Client Storage
```

1. User initiates login with username
2. Server sends WebAuthn challenge
3. User authenticates with passkey (biometric/PIN)
4. Server verifies the signature
5. Server generates JWT token
6. Client receives and stores token
7. Client uses token for subsequent requests

### 2. Protected Request Flow

```
Client → Add JWT to Header → Server Middleware → Validate Token → Extract Claims → Handle Request
```

1. Client retrieves token from localStorage
2. Client adds token to Authorization header
3. Server middleware intercepts request
4. Middleware validates token signature and expiration
5. Middleware extracts claims and adds to context
6. Handler accesses user info from context
7. Server returns protected resource

### 3. Token Refresh Flow

```
Client → Send Current Token → Validate → Generate New Token → Return to Client
```

1. Client detects token nearing expiration
2. Client sends current token to `/api/refresh`
3. Server validates current token
4. Server generates new token with extended expiration
5. Client replaces old token with new one

## Security Considerations

### Token Security

1. **Secret Key**: Use a strong, random secret key
   ```bash
   export JWT_SECRET=$(openssl rand -base64 32)
   ```

2. **Token Expiration**: Default 24 hours, configurable
   ```go
   jwtDuration := 24 * time.Hour
   ```

3. **HTTPS Only**: In production, always use HTTPS
   - Prevents token interception
   - Enable secure cookies if needed

4. **Token Storage**: localStorage vs cookies
   - **localStorage**: Simple, but vulnerable to XSS
   - **httpOnly cookies**: More secure, but requires CSRF protection
   - Current implementation uses localStorage for simplicity

### Best Practices

1. **Validate on Every Request**: Middleware validates all protected routes

2. **Short Expiration**: Keep token lifetime reasonable (24 hours default)

3. **Refresh Mechanism**: Implement token refresh to avoid re-authentication

4. **Revocation**: For critical operations, implement token blacklist
   - Store revoked tokens in Redis/database
   - Check blacklist in middleware

5. **Secure Secret**: Never commit JWT secret to version control
   ```bash
   # Use environment variable
   export JWT_SECRET="your-secret-key"
   ```

## API Endpoints

### Public Endpoints (No JWT Required)

- `POST /api/register/begin` - Start registration
- `POST /api/register/finish` - Complete registration
- `POST /api/login/begin` - Start login
- `POST /api/login/finish` - Complete login (returns JWT)
- `POST /api/logout` - Logout (client-side token removal)

### Protected Endpoints (JWT Required)

- `GET /api/user` - Get current user info
  ```bash
  curl -H "Authorization: Bearer <token>" http://localhost:8080/api/user
  ```

- `POST /api/refresh` - Refresh JWT token
  ```bash
  curl -X POST -H "Authorization: Bearer <token>" http://localhost:8080/api/refresh
  ```

## Testing JWT Authentication

### 1. Login and Get Token

```bash
# Start login
curl -X POST http://localhost:8080/api/login/begin \
  -H "Content-Type: application/json" \
  -d '{"username":"john"}'

# Complete login (use browser for WebAuthn)
# Response will include: {"token": "eyJhbGc...", "user": {...}}
```

### 2. Use Token for Protected Endpoint

```bash
TOKEN="your-jwt-token-here"

curl http://localhost:8080/api/user \
  -H "Authorization: Bearer $TOKEN"
```

### 3. Refresh Token

```bash
curl -X POST http://localhost:8080/api/refresh \
  -H "Authorization: Bearer $TOKEN"
```

## Advantages of JWT over Sessions

| Feature | JWT (Stateless) | Sessions (Stateful) |
|---------|----------------|---------------------|
| **Scalability** | ✅ Easy horizontal scaling | ❌ Requires session store sync |
| **Server Memory** | ✅ No server-side storage | ❌ Stores session data |
| **Cross-Domain** | ✅ Works across domains | ❌ Cookie domain restrictions |
| **Mobile Apps** | ✅ Easy to implement | ⚠️ Requires special handling |
| **Revocation** | ⚠️ Requires blacklist | ✅ Immediate revocation |
| **Token Size** | ⚠️ Larger (sent with each request) | ✅ Small session ID |

## Migration from Session-Based Auth

The application previously used cookie-based sessions. Key changes:

### Before (Session-Based)
```go
// Store user in session
session.Values["authenticated"] = true
session.Values["user_id"] = username
session.Save(r, w)
```

### After (JWT-Based)
```go
// Generate JWT token
token, err := h.jwtManager.GenerateToken(user.Name, user.DisplayName)

// Return token to client
json.NewEncoder(w).Encode(map[string]interface{}{
    "token": token,
    "user": user,
})
```

## Troubleshooting

### Token Expired Error

**Problem**: `401 Unauthorized - Token has expired`

**Solution**: 
- Use the refresh endpoint to get a new token
- Or re-authenticate with WebAuthn

### Invalid Token Error

**Problem**: `401 Unauthorized - Invalid token`

**Solution**:
- Check token format: `Bearer <token>`
- Verify JWT secret matches between requests
- Ensure token hasn't been tampered with

### Token Not Found

**Problem**: Protected endpoint returns 401

**Solution**:
- Check if token is stored in localStorage
- Verify Authorization header is included
- Check browser console for errors

## Configuration

### Environment Variables

```bash
# JWT secret key (required in production)
export JWT_SECRET="your-strong-secret-key"

# Token duration (optional, default 24h)
# Modify in main.go if needed
jwtDuration := 24 * time.Hour
```

### Production Checklist

- [ ] Use strong, random JWT secret
- [ ] Enable HTTPS
- [ ] Set appropriate token expiration
- [ ] Implement token refresh mechanism
- [ ] Add rate limiting on auth endpoints
- [ ] Consider token blacklist for revocation
- [ ] Monitor token usage and expiration
- [ ] Implement proper error handling
- [ ] Add logging for security events

## Resources

- [JWT.io](https://jwt.io/) - JWT debugger and documentation
- [RFC 7519](https://tools.ietf.org/html/rfc7519) - JWT specification
- [golang-jwt/jwt](https://github.com/golang-jwt/jwt) - Go JWT library
- [OWASP JWT Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_for_Java_Cheat_Sheet.html)
