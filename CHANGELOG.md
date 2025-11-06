# Changelog

## [2.1.0] - Cookie-Free Implementation

### Removed
- **Cookie dependencies completely removed**
- Removed `gorilla/sessions` library
- Removed `cookieStore` from Handler struct
- Removed all cookie-based session management

### Changed
- **WebAuthn ceremony sessions now use client-side storage**
- `BeginRegistration` returns `{publicKey, sessionId, username}`
- `BeginLogin` returns `{publicKey, sessionId, username}`
- `FinishRegistration` expects `{sessionId, username, credential}` in request body
- `FinishLogin` expects `{sessionId, username, credential}` in request body
- Frontend stores session ID in JavaScript variable (temporary)
- Frontend sends session ID back in finish requests

### Added
- `SESSION_STORAGE.md` - Complete documentation on client-side session storage
- Session ID returned in begin responses
- Session ID validation in finish handlers

### Fixed
- Response structure bug: Now correctly returns `options.Response` instead of `options`
- This fixes the `Cannot read properties of undefined (reading 'replace')` error

### Benefits
- ✅ No cookie management needed
- ✅ Better API compatibility (mobile apps, SPAs)
- ✅ No CORS cookie issues
- ✅ Cleaner separation: WebAuthn sessions vs JWT auth
- ✅ Simpler codebase

### Migration Notes

**Backend**: Session IDs are now returned in JSON response instead of cookies
**Frontend**: Session IDs are stored temporarily in JavaScript variables and sent in request body

---

## [2.0.0] - JWT Authentication Implementation

### Added
- **JWT-based stateless authentication** replacing session-based auth
- `auth/jwt.go` - JWT token generation and validation
- `auth/middleware.go` - JWT authentication middleware
- `JWT_AUTHENTICATION.md` - Comprehensive JWT documentation
- Token refresh endpoint `/api/refresh`
- localStorage-based token management in frontend
- JWT secret configuration via environment variable

### Changed
- **Breaking**: Login now returns JWT token instead of creating session
- **Breaking**: Protected endpoints require `Authorization: Bearer <token>` header
- Frontend now stores JWT in localStorage instead of cookies
- Logout is now client-side (removes token from localStorage)
- Cookie sessions only used for WebAuthn ceremony (registration/login flow)
- Updated `.env.example` with JWT_SECRET configuration
- Updated README.md with JWT authentication section

### Security Improvements
- Stateless authentication enables horizontal scaling
- No server-side session storage required
- Tokens are cryptographically signed (HMAC-SHA256)
- 24-hour token expiration (configurable)
- Token refresh mechanism to avoid re-authentication

### Technical Details

#### Backend Changes
- Added `github.com/golang-jwt/jwt/v5` dependency
- Modified `handlers.Handler` to include `jwtManager`
- Updated `FinishLogin` to generate and return JWT token
- Updated `GetCurrentUser` to extract claims from JWT context
- Added `RefreshToken` handler for token renewal
- Protected routes now use JWT middleware

#### Frontend Changes
- Added token management functions (getToken, setToken, removeToken)
- Updated `login()` to store JWT token
- Updated `checkAuth()` to include Authorization header
- Updated `logout()` to remove token from localStorage
- All authenticated requests now include Bearer token

### Migration Guide

If upgrading from session-based version:

1. **Server**: JWT tokens are now returned on successful login
2. **Client**: Store token in localStorage and include in Authorization header
3. **Environment**: Set `JWT_SECRET` environment variable
4. **Sessions**: Cookie sessions only used during WebAuthn ceremony

### API Changes

#### Login Response (Before)
```json
{
  "status": "success",
  "message": "Login completed successfully",
  "user": {
    "username": "john",
    "display_name": "John Doe"
  }
}
```

#### Login Response (After)
```json
{
  "status": "success",
  "message": "Login completed successfully",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "username": "john",
    "display_name": "John Doe"
  }
}
```

#### Protected Endpoint Usage (Before)
```bash
curl http://localhost:8080/api/user
# Uses session cookie automatically
```

#### Protected Endpoint Usage (After)
```bash
curl http://localhost:8080/api/user \
  -H "Authorization: Bearer <your-jwt-token>"
```

### New Endpoints

- `POST /api/refresh` - Refresh JWT token (requires valid token)

### Configuration

New environment variable:
```bash
export JWT_SECRET="your-secret-key-change-in-production"
```

### Files Added
- `auth/jwt.go` - JWT manager implementation
- `auth/middleware.go` - JWT authentication middleware
- `JWT_AUTHENTICATION.md` - JWT documentation

### Files Modified
- `main.go` - Initialize JWT manager
- `handlers/handlers.go` - JWT token generation and validation
- `static/app.js` - Token storage and Authorization header
- `README.md` - JWT authentication section
- `.env.example` - JWT configuration
- `go.mod` - JWT dependency

---

## [1.0.0] - Initial Release

### Added
- WebAuthn registration and authentication
- In-memory user and credential storage
- Session-based authentication
- Modern responsive web UI
- Comprehensive documentation with Mermaid diagrams
- Support for platform and roaming authenticators
