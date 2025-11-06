# FIDO Passkey WebAuthn

A comprehensive guide to understanding and implementing FIDO Passkey WebAuthn authentication with **JWT-based stateless sessions**.

**🚀 [Quick Start Guide](QUICKSTART.md)** - Get the demo running in 5 minutes!

**🔐 [JWT Authentication Guide](JWT_AUTHENTICATION.md)** - Learn about the stateless authentication implementation

**📦 [Client-Side Session Storage](SESSION_STORAGE.md)** - Understand how WebAuthn ceremonies work without cookies

## Table of Contents

- [Quick Start](#quick-start)
- [What is FIDO WebAuthn?](#what-is-fido-webauthn)
- [Core Concepts](#core-concepts)
- [Registration Flow](#registration-flow)
- [Authentication Flow](#authentication-flow)
- [Key Security Features](#key-security-features)
- [JWT Authentication](#jwt-authentication)
- [Implementation Guide](#implementation-guide)

## Quick Start

```bash
# Install dependencies
go mod download

# Run the server
go run main.go

# Open browser
open http://localhost:8080
```

For detailed instructions, see [QUICKSTART.md](QUICKSTART.md).

## What is FIDO WebAuthn?

**FIDO (Fast IDentity Online)** is an authentication standard that enables passwordless authentication. **WebAuthn** is the W3C web standard that implements FIDO2 in web browsers, allowing websites to use public key cryptography for user authentication instead of passwords.

## Core Concepts

### Passkeys

- **Modern replacement for passwords**: Cryptographic credentials that are more secure and user-friendly
- **Cryptographic key pairs**: Private key stored securely on device, public key stored on server
- **Phishing-resistant**: Keys are bound to specific domains
- **Synced across devices**: Via platform providers (Apple iCloud Keychain, Google Password Manager, etc.)
- **Multi-device support**: Use passkeys across your phones, tablets, and computers

### Key Components

#### 1. Relying Party (RP)
Your web application/server that:
- Initiates registration and authentication ceremonies
- Stores public keys and credential IDs
- Verifies authentication responses
- Manages user sessions

#### 2. Authenticator
User's device (phone, laptop, security key) that:
- Generates and stores private keys in secure hardware
- Signs challenges during authentication
- Performs user verification (biometrics, PIN)
- Can be **platform authenticators** (built-in Touch ID, Face ID, Windows Hello) or **roaming authenticators** (USB security keys like YubiKey)

#### 3. Client
Web browser that:
- Mediates between RP and authenticator
- Implements WebAuthn JavaScript API (`navigator.credentials`)
- Handles user consent and UI

## Registration Flow

The registration ceremony creates a new credential for a user.

```mermaid
sequenceDiagram
    participant User
    participant Browser
    participant Server
    participant Authenticator

    User->>Browser: Click "Register"
    Browser->>Server: Request registration options
    Server->>Server: Generate random challenge
    Server->>Browser: Return challenge + RP info + user info
    Browser->>Authenticator: navigator.credentials.create()
    Authenticator->>User: Request biometric/PIN
    User->>Authenticator: Provide verification
    Authenticator->>Authenticator: Generate key pair
    Authenticator->>Authenticator: Store private key securely
    Authenticator->>Browser: Return public key + credential ID + attestation
    Browser->>Server: Send credential response
    Server->>Server: Verify attestation
    Server->>Server: Store public key + credential ID
    Server->>Browser: Registration success
    Browser->>User: Show success message
```

### Registration Steps

1. **Server generates challenge**: Creates random bytes (typically 32 bytes) to prevent replay attacks
2. **Client calls `navigator.credentials.create()`**: Passes challenge, RP info, and user info
3. **Authenticator creates key pair**: Private key stored in secure hardware (TPM, Secure Enclave), never leaves device
4. **Client returns credential**: Contains public key, credential ID, and optional attestation
5. **Server verifies and stores**: Validates response format and stores public key associated with user

### Registration Request Example

```javascript
const publicKeyCredentialCreationOptions = {
    challenge: Uint8Array.from(randomStringFromServer, c => c.charCodeAt(0)),
    rp: {
        name: "Example Corp",
        id: "example.com"
    },
    user: {
        id: Uint8Array.from("UZSL85T9AFC", c => c.charCodeAt(0)),
        name: "user@example.com",
        displayName: "John Doe"
    },
    pubKeyCredParams: [{alg: -7, type: "public-key"}],
    authenticatorSelection: {
        authenticatorAttachment: "platform",
        userVerification: "required"
    },
    timeout: 60000,
    attestation: "none"
};

const credential = await navigator.credentials.create({
    publicKey: publicKeyCredentialCreationOptions
});
```

## Authentication Flow

The authentication ceremony verifies a user with an existing credential.

```mermaid
sequenceDiagram
    participant User
    participant Browser
    participant Server
    participant Authenticator

    User->>Browser: Click "Sign In"
    Browser->>Server: Request authentication options
    Server->>Server: Generate random challenge
    Server->>Browser: Return challenge + allowed credentials
    Browser->>Authenticator: navigator.credentials.get()
    Authenticator->>User: Request biometric/PIN
    User->>Authenticator: Provide verification
    Authenticator->>Authenticator: Retrieve private key
    Authenticator->>Authenticator: Sign challenge
    Authenticator->>Browser: Return assertion (signed challenge + credential ID)
    Browser->>Server: Send authentication response
    Server->>Server: Lookup public key by credential ID
    Server->>Server: Verify signature with public key
    Server->>Server: Create session
    Server->>Browser: Authentication success + session token
    Browser->>User: Redirect to dashboard
```

### Authentication Steps

1. **Server generates challenge**: New random challenge for this authentication attempt
2. **Client calls `navigator.credentials.get()`**: Passes challenge and list of allowed credential IDs
3. **Authenticator signs challenge**: Uses stored private key to create digital signature
4. **Client returns assertion**: Contains signed challenge, credential ID, and authenticator data
5. **Server verifies signature**: Uses stored public key to verify the signature is valid

### Authentication Request Example

```javascript
const publicKeyCredentialRequestOptions = {
    challenge: Uint8Array.from(randomStringFromServer, c => c.charCodeAt(0)),
    allowCredentials: [{
        id: Uint8Array.from(credentialId, c => c.charCodeAt(0)),
        type: 'public-key',
        transports: ['usb', 'ble', 'nfc', 'internal']
    }],
    timeout: 60000,
    userVerification: "required"
};

const assertion = await navigator.credentials.get({
    publicKey: publicKeyCredentialRequestOptions
});
```

## Key Security Features

### 1. Phishing-Resistant
- **Origin binding**: Credentials are cryptographically bound to the domain
- **No credential reuse**: Each site gets unique credentials
- **Browser enforced**: Cannot be bypassed by malicious scripts

### 2. No Shared Secrets
- **Private keys never leave device**: Stored in secure hardware (TPM, Secure Enclave)
- **Public key cryptography**: Server only stores public keys
- **No password databases to breach**: Even if server is compromised, attackers can't impersonate users

### 3. User Verification
- **Built-in 2FA**: Combines possession (device) + verification (biometric/PIN)
- **Biometric authentication**: Touch ID, Face ID, Windows Hello
- **PIN fallback**: When biometrics unavailable

### 4. Attestation
- **Optional cryptographic proof**: Verifies authenticator type and manufacturer
- **Enterprise policies**: Can require specific authenticator models
- **Privacy considerations**: Can be set to "none" for privacy

### 5. Replay Attack Prevention
- **Challenge-response**: Each authentication uses unique random challenge
- **Signature counter**: Detects cloned authenticators
- **Time-bound**: Challenges expire after timeout

## JWT Authentication

After successful WebAuthn authentication, the application uses **JWT (JSON Web Tokens)** for stateless session management.

### Benefits

- **Stateless**: No server-side session storage required
- **Scalable**: Easy horizontal scaling across multiple servers
- **Secure**: Cryptographically signed tokens
- **Flexible**: Works across different services and domains

### How It Works

1. **Login**: User authenticates with WebAuthn passkey
2. **Token Generation**: Server generates JWT token with user claims
3. **Token Storage**: Client stores token in localStorage
4. **Protected Requests**: Client includes token in Authorization header
5. **Token Validation**: Server middleware validates token on each request

### Example Token Flow

```javascript
// After successful login
const result = await finishResponse.json();
localStorage.setItem('jwt_token', result.token);

// Making authenticated requests
const token = localStorage.getItem('jwt_token');
fetch('/api/user', {
    headers: {
        'Authorization': `Bearer ${token}`
    }
});
```

For detailed information, see [JWT_AUTHENTICATION.md](JWT_AUTHENTICATION.md).

## System Architecture

```mermaid
graph TB
    subgraph "Client Side"
        A[Web Browser]
        B[WebAuthn API]
        C[Platform Authenticator<br/>Touch ID, Face ID, Windows Hello]
        D[Roaming Authenticator<br/>USB Security Key]
    end
    
    subgraph "Server Side"
        E[Web Server]
        F[WebAuthn Library]
        G[Database]
    end
    
    A --> B
    B --> C
    B --> D
    A <--> E
    E --> F
    F --> G
    
    G -.->|Stores| H[User Info<br/>Public Keys<br/>Credential IDs<br/>Sign Count]
```

## Data Flow Overview

```mermaid
flowchart LR
    A[User Action] --> B{Registration or<br/>Authentication?}
    B -->|Registration| C[Create Credential]
    B -->|Authentication| D[Get Credential]
    
    C --> E[Generate Key Pair]
    E --> F[Store Private Key<br/>in Device]
    F --> G[Send Public Key<br/>to Server]
    G --> H[Server Stores<br/>Public Key]
    
    D --> I[Sign Challenge<br/>with Private Key]
    I --> J[Send Signature<br/>to Server]
    J --> K[Server Verifies<br/>with Public Key]
    K --> L{Valid?}
    L -->|Yes| M[Grant Access]
    L -->|No| N[Deny Access]
```

## Implementation Guide

### For Go Projects

1. **Add WebAuthn library**:
```bash
go get github.com/go-webauthn/webauthn
```

2. **Initialize WebAuthn**:
```go
import "github.com/go-webauthn/webauthn/webauthn"

wconfig := &webauthn.Config{
    RPDisplayName: "Example Corp",
    RPID:          "example.com",
    RPOrigins:     []string{"https://example.com"},
}

webAuthn, err := webauthn.New(wconfig)
```

3. **Implement User Model**:
```go
type User struct {
    ID          []byte
    Name        string
    Credentials []webauthn.Credential
}

func (u User) WebAuthnID() []byte {
    return u.ID
}

func (u User) WebAuthnName() string {
    return u.Name
}

func (u User) WebAuthnDisplayName() string {
    return u.Name
}

func (u User) WebAuthnCredentials() []webauthn.Credential {
    return u.Credentials
}
```

4. **Create Registration Endpoint**:
```go
func BeginRegistration(w http.ResponseWriter, r *http.Request) {
    user := getUser() // Your user lookup logic
    
    options, session, err := webAuthn.BeginRegistration(user)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    // Store session temporarily
    storeSession(session)
    
    json.NewEncoder(w).Encode(options)
}

func FinishRegistration(w http.ResponseWriter, r *http.Request) {
    user := getUser()
    session := getSession()
    
    credential, err := webAuthn.FinishRegistration(user, session, r)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // Save credential to database
    saveCredential(user, credential)
    
    w.WriteHeader(http.StatusOK)
}
```

5. **Create Authentication Endpoint**:
```go
func BeginLogin(w http.ResponseWriter, r *http.Request) {
    user := getUser()
    
    options, session, err := webAuthn.BeginLogin(user)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    storeSession(session)
    
    json.NewEncoder(w).Encode(options)
}

func FinishLogin(w http.ResponseWriter, r *http.Request) {
    user := getUser()
    session := getSession()
    
    credential, err := webAuthn.FinishLogin(user, session, r)
    if err != nil {
        http.Error(w, err.Error(), http.StatusUnauthorized)
        return
    }
    
    // Update credential sign count
    updateCredential(credential)
    
    // Create user session
    createUserSession(w, user)
    
    w.WriteHeader(http.StatusOK)
}
```

## Browser Support

WebAuthn is supported in all modern browsers:
- ✅ Chrome 67+
- ✅ Firefox 60+
- ✅ Safari 13+
- ✅ Edge 18+
- ✅ Opera 54+

## Resources

- [WebAuthn Specification](https://www.w3.org/TR/webauthn/)
- [FIDO Alliance](https://fidoalliance.org/)
- [go-webauthn Library](https://github.com/go-webauthn/webauthn)
- [WebAuthn Guide (MDN)](https://developer.mozilla.org/en-US/docs/Web/API/Web_Authentication_API)

## License

MIT
