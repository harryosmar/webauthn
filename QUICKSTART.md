# Quick Start Guide

This guide will help you get the WebAuthn demo application up and running in minutes.

## Prerequisites

- Go 1.23.4 or later
- A modern web browser (Chrome, Firefox, Safari, or Edge)
- A device with a built-in authenticator (Touch ID, Face ID, Windows Hello) or a USB security key

## Installation

1. **Clone or navigate to the repository**:
```bash
cd /Users/harry/go/src/github.com/harryosmar/webauthn
```

2. **Install dependencies**:
```bash
go mod download
```

3. **Build the application**:
```bash
go build -o webauthn-server
```

## Running the Application

### Option 1: Run directly with Go

```bash
go run main.go
```

### Option 2: Run the compiled binary

```bash
./webauthn-server
```

### Option 3: Run with custom configuration

```bash
export RP_DISPLAY_NAME="My WebAuthn App"
export RP_ID="localhost"
export RP_ORIGIN="http://localhost:8080"
export PORT="8080"
go run main.go
```

## Using the Application

1. **Open your browser** and navigate to:
   ```
   http://localhost:8080
   ```

2. **Register a new account**:
   - Click "Register" link
   - Enter a username (e.g., "john")
   - Enter a display name (e.g., "John Doe")
   - Click "Register with Passkey"
   - Follow your browser's prompts to create a passkey (Touch ID, Face ID, etc.)

3. **Sign in**:
   - Enter your username
   - Click "Sign In with Passkey"
   - Authenticate with your biometric or security key

4. **View your dashboard**:
   - After successful authentication, you'll see your user information
   - Click "Logout" to sign out

## Testing Different Authenticators

### Platform Authenticator (Built-in)
- **macOS**: Touch ID
- **iOS**: Face ID or Touch ID
- **Windows**: Windows Hello
- **Android**: Fingerprint or Face Unlock

### Roaming Authenticator (External)
- USB security keys (YubiKey, Titan Key, etc.)
- Bluetooth or NFC security keys

## Browser Support

| Browser | Version | Support |
|---------|---------|---------|
| Chrome  | 67+     | ✅ Full |
| Firefox | 60+     | ✅ Full |
| Safari  | 13+     | ✅ Full |
| Edge    | 18+     | ✅ Full |

## Troubleshooting

### "User not found" error
- Make sure you've registered first before trying to log in

### "No credentials available" error
- Your browser may not support WebAuthn
- Check if you're using HTTPS (required in production)
- Ensure your device has a compatible authenticator

### "Registration failed" error
- Try a different browser
- Check browser console for detailed error messages
- Ensure you're using localhost or HTTPS

### Port already in use
- Change the port: `PORT=3000 go run main.go`
- Or kill the process using port 8080

## Development

### Project Structure
```
.
├── main.go              # Application entry point
├── models/
│   └── user.go         # User model implementing WebAuthn interface
├── store/
│   └── store.go        # In-memory storage for users and sessions
├── handlers/
│   └── handlers.go     # HTTP handlers for registration and authentication
└── static/
    ├── index.html      # Frontend HTML
    ├── style.css       # Styling
    └── app.js          # WebAuthn client-side logic
```

### Adding Features

**Persistent Storage**: Replace in-memory stores with a database (PostgreSQL, MySQL, etc.)

**User Management**: Add endpoints for listing/deleting credentials

**Multi-factor**: Combine passkeys with other authentication methods

**Attestation**: Enable attestation to verify authenticator types

## Production Deployment

For production use, you MUST:

1. **Use HTTPS**: WebAuthn requires HTTPS (except for localhost)
   ```bash
   export RP_ORIGIN="https://yourdomain.com"
   export RP_ID="yourdomain.com"
   ```

2. **Set secure cookies**: Update `main.go` to set `Secure: true` for cookies

3. **Use persistent storage**: Replace in-memory stores with a database

4. **Add rate limiting**: Protect against brute force attacks

5. **Enable logging**: Add proper logging and monitoring

6. **Set session secrets**: Use secure random session keys (not generated at runtime)

## Next Steps

- Read the full [README.md](README.md) for detailed WebAuthn concepts
- Explore the [WebAuthn specification](https://www.w3.org/TR/webauthn/)
- Check out [webauthn.guide](https://webauthn.guide) for interactive examples
- Review the [go-webauthn documentation](https://github.com/go-webauthn/webauthn)

## Support

For issues or questions:
- Check the browser console for error messages
- Review the server logs
- Consult the WebAuthn specification
- Open an issue on GitHub

Happy passwordless authentication! 🔐
