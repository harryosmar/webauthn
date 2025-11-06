# Client-Side Session Storage

This document explains how the application uses **client-side session storage** for WebAuthn ceremonies instead of server-side cookies.

## Overview

The WebAuthn authentication flow requires a two-step process:
1. **Begin** - Server generates a challenge
2. **Finish** - Client proves possession of the private key

Previously, we used server-side cookies to maintain state between these steps. Now we use **client-side session storage** where the server returns a session ID that the client sends back.

## Why Client-Side Session Storage?

### Benefits

- ✅ **No cookie dependency**: Completely stateless from a cookie perspective
- ✅ **Simpler architecture**: No need for cookie store management
- ✅ **Better for APIs**: Works seamlessly with mobile apps and SPAs
- ✅ **CORS-friendly**: No cookie domain restrictions
- ✅ **Cleaner separation**: WebAuthn ceremony sessions separate from authentication

### Trade-offs

- ⚠️ **Client must store session ID**: Requires JavaScript to handle session ID
- ⚠️ **Session ID in request body**: Slightly larger request payload

## How It Works

### Registration Flow

```mermaid
sequenceDiagram
    participant Client
    participant Server
    participant SessionStore

    Client->>Server: POST /api/register/begin<br/>{username, display_name}
    Server->>SessionStore: Save WebAuthn session data
    SessionStore-->>Server: Return sessionId
    Server-->>Client: {publicKey, sessionId, username}
    
    Note over Client: Store sessionId temporarily<br/>in JavaScript variable
    
    Client->>Client: Create credential with passkey
    
    Client->>Server: POST /api/register/finish<br/>{sessionId, username, credential}
    Server->>SessionStore: Retrieve session data by sessionId
    SessionStore-->>Server: Return session data
    Server->>Server: Verify credential
    Server->>SessionStore: Delete sessionId
    Server-->>Client: {status: "success"}
```

### Authentication Flow

```mermaid
sequenceDiagram
    participant Client
    participant Server
    participant SessionStore

    Client->>Server: POST /api/login/begin<br/>{username}
    Server->>SessionStore: Save WebAuthn session data
    SessionStore-->>Server: Return sessionId
    Server-->>Client: {publicKey, sessionId, username}
    
    Note over Client: Store sessionId temporarily<br/>in JavaScript variable
    
    Client->>Client: Sign challenge with passkey
    
    Client->>Server: POST /api/login/finish<br/>{sessionId, username, credential}
    Server->>SessionStore: Retrieve session data by sessionId
    SessionStore-->>Server: Return session data
    Server->>Server: Verify signature
    Server->>SessionStore: Delete sessionId
    Server->>Server: Generate JWT token
    Server-->>Client: {token, user}
    
    Note over Client: Store JWT token<br/>in localStorage
```

## Implementation Details

### Backend (Go)

#### Begin Registration

```go
func (h *Handler) BeginRegistration(w http.ResponseWriter, r *http.Request) {
    // ... create user ...
    
    // Generate WebAuthn options
    options, sessionData, err := h.webAuthn.BeginRegistration(user)
    
    // Save session data and get session ID
    sessionID, err := h.sessionStore.SaveSession(sessionData)
    
    // Return options WITH session ID
    json.NewEncoder(w).Encode(map[string]interface{}{
        "publicKey": options,
        "sessionId": sessionID,
        "username":  username,
    })
}
```

#### Finish Registration

```go
func (h *Handler) FinishRegistration(w http.ResponseWriter, r *http.Request) {
    // Parse request body to get session ID
    var req struct {
        SessionID  string          `json:"sessionId"`
        Username   string          `json:"username"`
        Credential json.RawMessage `json:"credential"`
    }
    json.NewDecoder(r.Body).Decode(&req)
    
    // Retrieve session data using session ID
    sessionData, err := h.sessionStore.GetSession(req.SessionID)
    
    // Verify credential
    credential, err := h.webAuthn.FinishRegistration(user, *sessionData, r)
    
    // Clean up session
    h.sessionStore.DeleteSession(req.SessionID)
}
```

### Frontend (JavaScript)

#### Registration

```javascript
async function register() {
    // Step 1: Begin registration
    const beginResponse = await fetch('/api/register/begin', {
        method: 'POST',
        body: JSON.stringify({ username, display_name })
    });
    
    // Extract session ID from response
    const { publicKey, sessionId, username: returnedUsername } = await beginResponse.json();
    
    // Step 2: Create credential
    const credential = await navigator.credentials.create({ publicKey });
    
    // Step 3: Finish registration - send session ID back
    const finishResponse = await fetch('/api/register/finish', {
        method: 'POST',
        body: JSON.stringify({
            sessionId: sessionId,        // Send it back!
            username: returnedUsername,
            credential: credentialJSON
        })
    });
}
```

#### Login

```javascript
async function login() {
    // Step 1: Begin login
    const beginResponse = await fetch('/api/login/begin', {
        method: 'POST',
        body: JSON.stringify({ username })
    });
    
    // Extract session ID from response
    const { publicKey, sessionId, username: returnedUsername } = await beginResponse.json();
    
    // Step 2: Get credential (sign challenge)
    const assertion = await navigator.credentials.get({ publicKey });
    
    // Step 3: Finish login - send session ID back
    const finishResponse = await fetch('/api/login/finish', {
        method: 'POST',
        body: JSON.stringify({
            sessionId: sessionId,        // Send it back!
            username: returnedUsername,
            credential: assertionJSON
        })
    });
    
    // Store JWT token
    const result = await finishResponse.json();
    localStorage.setItem('jwt_token', result.token);
}
```

## Session Lifecycle

### Session Creation

1. User initiates registration or login
2. Server generates WebAuthn challenge
3. Server stores session data in memory with random session ID
4. Server returns session ID to client

### Session Usage

1. Client stores session ID in JavaScript variable (temporary)
2. Client performs WebAuthn ceremony (create/get credential)
3. Client sends session ID back with credential
4. Server retrieves session data using session ID
5. Server verifies credential

### Session Cleanup

1. After successful verification, server deletes session
2. Session ID becomes invalid
3. Client discards session ID (no longer needed)

## Security Considerations

### Session ID Security

1. **Random Generation**: Session IDs are cryptographically random (32 bytes)
   ```go
   sessionID := make([]byte, 32)
   rand.Read(sessionID)
   sessionIDStr := base64.URLEncoding.EncodeToString(sessionID)
   ```

2. **Short-Lived**: Sessions are only valid during the WebAuthn ceremony (seconds to minutes)

3. **Single-Use**: Sessions are deleted after successful verification

4. **Server-Side Validation**: Session data never leaves the server

### Attack Mitigation

**Session Hijacking**: 
- Session IDs are short-lived
- Sessions are deleted after use
- Challenge-response prevents replay attacks

**MITM Attacks**:
- Use HTTPS in production
- WebAuthn origin binding prevents credential theft

**Session Fixation**:
- New session ID generated for each ceremony
- Session ID not predictable

## Comparison: Cookies vs Client-Side Storage

| Aspect | Server-Side Cookies | Client-Side Session Storage |
|--------|--------------------|-----------------------------|
| **Storage Location** | Server (cookie store) | Client (JavaScript variable) |
| **Transmission** | Automatic (HTTP headers) | Manual (request body) |
| **CORS** | Requires credentials: true | No special handling |
| **Mobile Apps** | Requires cookie handling | Native JSON handling |
| **State Management** | Server maintains state | Client maintains state |
| **Cleanup** | Server manages expiration | Client discards after use |
| **Dependencies** | Requires cookie library | No extra dependencies |

## API Request/Response Examples

### Begin Registration

**Request:**
```http
POST /api/register/begin HTTP/1.1
Content-Type: application/json

{
  "username": "john",
  "display_name": "John Doe"
}
```

**Response:**
```json
{
  "publicKey": {
    "challenge": "random-base64-challenge",
    "rp": { "name": "WebAuthn Demo", "id": "localhost" },
    "user": {
      "id": "user-id-base64",
      "name": "john",
      "displayName": "John Doe"
    },
    "pubKeyCredParams": [{"alg": -7, "type": "public-key"}],
    "timeout": 60000,
    "attestation": "none"
  },
  "sessionId": "random-session-id-base64",
  "username": "john"
}
```

### Finish Registration

**Request:**
```http
POST /api/register/finish HTTP/1.1
Content-Type: application/json

{
  "sessionId": "random-session-id-base64",
  "username": "john",
  "credential": {
    "id": "credential-id",
    "rawId": "credential-raw-id-base64",
    "type": "public-key",
    "response": {
      "attestationObject": "attestation-base64",
      "clientDataJSON": "client-data-base64"
    }
  }
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Registration completed successfully"
}
```

## Migration from Cookies

If you're migrating from cookie-based sessions:

### Backend Changes

**Before:**
```go
// Store in cookie
session, _ := h.cookieStore.Get(r, sessionName)
session.Values["sessionId"] = sessionID
session.Save(r, w)

// Retrieve from cookie
sessionID := session.Values["sessionId"].(string)
```

**After:**
```go
// Return in response
json.NewEncoder(w).Encode(map[string]interface{}{
    "sessionId": sessionID,
    // ... other data
})

// Get from request body
var req struct {
    SessionID string `json:"sessionId"`
}
json.NewDecoder(r.Body).Decode(&req)
sessionID := req.SessionID
```

### Frontend Changes

**Before:**
```javascript
// Cookies handled automatically
const response = await fetch('/api/register/finish', {
    method: 'POST',
    body: JSON.stringify(credential)
});
```

**After:**
```javascript
// Store session ID from begin response
const { sessionId } = await beginResponse.json();

// Send session ID in finish request
const response = await fetch('/api/register/finish', {
    method: 'POST',
    body: JSON.stringify({
        sessionId: sessionId,
        credential: credential
    })
});
```

## Best Practices

1. **Keep Session IDs Temporary**: Don't store in localStorage, only in variables
2. **Validate Session IDs**: Always check if session exists before use
3. **Clean Up Sessions**: Delete sessions after use to prevent memory leaks
4. **Use HTTPS**: Always use HTTPS in production
5. **Short Expiration**: Set reasonable timeout for WebAuthn ceremonies (60 seconds)
6. **Error Handling**: Handle missing or invalid session IDs gracefully

## Troubleshooting

### "Session not found" Error

**Cause**: Session ID is invalid or expired

**Solution**:
- Ensure session ID is passed correctly from begin to finish
- Check if session was already used (single-use)
- Verify session hasn't expired

### "Session ID required" Error

**Cause**: Session ID not included in request

**Solution**:
- Check that `sessionId` is in request body
- Verify JSON structure matches expected format
- Ensure session ID from begin response is captured

### Session Memory Leak

**Cause**: Sessions not being cleaned up

**Solution**:
- Ensure `DeleteSession` is called after verification
- Implement session expiration/cleanup mechanism
- Monitor session store size

## Conclusion

Client-side session storage provides a cleaner, more scalable approach to managing WebAuthn ceremony state. By removing cookie dependencies, the application becomes more flexible and easier to integrate with various client types (web, mobile, desktop).

The session ID is only used temporarily during the WebAuthn ceremony and is immediately discarded after use, making it a secure and efficient solution.
