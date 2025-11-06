// Utility functions
function showMessage(message, type = 'success') {
    const messageEl = document.getElementById('message');
    messageEl.textContent = message;
    messageEl.className = `message ${type}`;
    messageEl.classList.remove('hidden');
    
    setTimeout(() => {
        messageEl.classList.add('hidden');
    }, 5000);
}

function setLoading(button, loading) {
    if (loading) {
        button.disabled = true;
        button.classList.add('loading');
    } else {
        button.disabled = false;
        button.classList.remove('loading');
    }
}

// Convert base64url to ArrayBuffer
function base64urlToBuffer(base64url) {
    const base64 = base64url.replace(/-/g, '+').replace(/_/g, '/');
    const padLen = (4 - (base64.length % 4)) % 4;
    const padded = base64 + '='.repeat(padLen);
    const binary = atob(padded);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
        bytes[i] = binary.charCodeAt(i);
    }
    return bytes.buffer;
}

// Convert ArrayBuffer to base64url
function bufferToBase64url(buffer) {
    const bytes = new Uint8Array(buffer);
    let binary = '';
    for (let i = 0; i < bytes.length; i++) {
        binary += String.fromCharCode(bytes[i]);
    }
    const base64 = btoa(binary);
    return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=/g, '');
}

// Token management
function getToken() {
    return localStorage.getItem('jwt_token');
}

function setToken(token) {
    localStorage.setItem('jwt_token', token);
}

function removeToken() {
    localStorage.removeItem('jwt_token');
}

// Check if user is authenticated
async function checkAuth() {
    const token = getToken();
    if (!token) {
        return false;
    }

    try {
        const response = await fetch('/api/user', {
            headers: {
                'Authorization': `Bearer ${token}`
            }
        });
        
        if (response.ok) {
            const user = await response.json();
            showDashboard(user);
            return true;
        } else if (response.status === 401) {
            // Token expired or invalid
            removeToken();
        }
    } catch (error) {
        console.log('Not authenticated:', error);
    }
    return false;
}

// Show dashboard
function showDashboard(user) {
    document.getElementById('auth-section').classList.add('hidden');
    document.getElementById('dashboard-section').classList.remove('hidden');
    document.getElementById('user-displayname').textContent = user.display_name;
    document.getElementById('user-username').textContent = user.username;
    document.getElementById('user-credentials').textContent = user.credentials;
}

// Show login form
function showLogin() {
    document.getElementById('login-form').classList.remove('hidden');
    document.getElementById('register-form').classList.add('hidden');
    document.getElementById('dashboard-section').classList.add('hidden');
    document.getElementById('auth-section').classList.remove('hidden');
}

// Show register form
function showRegister() {
    document.getElementById('login-form').classList.add('hidden');
    document.getElementById('register-form').classList.remove('hidden');
    document.getElementById('dashboard-section').classList.add('hidden');
    document.getElementById('auth-section').classList.remove('hidden');
}

// Registration
async function register() {
    const username = document.getElementById('register-username').value.trim();
    const displayName = document.getElementById('register-displayname').value.trim();
    const button = document.getElementById('register-btn');

    if (!username) {
        showMessage('Please enter a username', 'error');
        return;
    }

    setLoading(button, true);

    try {
        // Begin registration
        const beginResponse = await fetch('/api/register/begin', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, display_name: displayName || username })
        });

        if (!beginResponse.ok) {
            const error = await beginResponse.text();
            throw new Error(error);
        }

        const { publicKey, sessionId, username: returnedUsername } = await beginResponse.json();

        // Convert base64url strings to ArrayBuffers
        publicKey.challenge = base64urlToBuffer(publicKey.challenge);
        publicKey.user.id = base64urlToBuffer(publicKey.user.id);

        if (publicKey.excludeCredentials) {
            publicKey.excludeCredentials = publicKey.excludeCredentials.map(cred => ({
                ...cred,
                id: base64urlToBuffer(cred.id)
            }));
        }

        // Create credential
        const credential = await navigator.credentials.create({ publicKey });

        // Prepare credential for server
        const credentialJSON = {
            id: credential.id,
            rawId: bufferToBase64url(credential.rawId),
            type: credential.type,
            response: {
                attestationObject: bufferToBase64url(credential.response.attestationObject),
                clientDataJSON: bufferToBase64url(credential.response.clientDataJSON)
            }
        };

        // Finish registration with session ID and username
        const finishResponse = await fetch('/api/register/finish', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                sessionId: sessionId,
                username: returnedUsername,
                credential: credentialJSON
            })
        });

        if (!finishResponse.ok) {
            const error = await finishResponse.text();
            throw new Error(error);
        }

        showMessage('Registration successful! You can now sign in.', 'success');
        setTimeout(() => showLogin(), 2000);

    } catch (error) {
        console.error('Registration error:', error);
        showMessage(`Registration failed: ${error.message}`, 'error');
    } finally {
        setLoading(button, false);
    }
}

// Login
async function login() {
    const username = document.getElementById('login-username').value.trim();
    const button = document.getElementById('login-btn');

    if (!username) {
        showMessage('Please enter a username', 'error');
        return;
    }

    setLoading(button, true);

    try {
        // Begin login
        const beginResponse = await fetch('/api/login/begin', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username })
        });

        if (!beginResponse.ok) {
            const error = await beginResponse.text();
            throw new Error(error);
        }

        const { publicKey, sessionId, username: returnedUsername } = await beginResponse.json();

        // Convert base64url strings to ArrayBuffers
        publicKey.challenge = base64urlToBuffer(publicKey.challenge);

        if (publicKey.allowCredentials) {
            publicKey.allowCredentials = publicKey.allowCredentials.map(cred => ({
                ...cred,
                id: base64urlToBuffer(cred.id)
            }));
        }

        // Get credential
        const assertion = await navigator.credentials.get({ publicKey });

        // Prepare assertion for server
        const assertionJSON = {
            id: assertion.id,
            rawId: bufferToBase64url(assertion.rawId),
            type: assertion.type,
            response: {
                authenticatorData: bufferToBase64url(assertion.response.authenticatorData),
                clientDataJSON: bufferToBase64url(assertion.response.clientDataJSON),
                signature: bufferToBase64url(assertion.response.signature),
                userHandle: assertion.response.userHandle ? bufferToBase64url(assertion.response.userHandle) : null
            }
        };

        // Finish login with session ID and username
        const finishResponse = await fetch('/api/login/finish', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                sessionId: sessionId,
                username: returnedUsername,
                credential: assertionJSON
            })
        });

        if (!finishResponse.ok) {
            const error = await finishResponse.text();
            throw new Error(error);
        }

        const result = await finishResponse.json();
        
        // Store JWT token
        setToken(result.token);
        
        showMessage('Login successful!', 'success');
        showDashboard(result.user);

    } catch (error) {
        console.error('Login error:', error);
        showMessage(`Login failed: ${error.message}`, 'error');
    } finally {
        setLoading(button, false);
    }
}

// Logout
async function logout() {
    const button = document.getElementById('logout-btn');
    setLoading(button, true);

    try {
        // Remove JWT token from localStorage
        removeToken();
        
        // Optional: notify server (for logging purposes)
        await fetch('/api/logout', {
            method: 'POST'
        });

        showMessage('Logged out successfully', 'success');
        showLogin();
        document.getElementById('login-username').value = '';

    } catch (error) {
        console.error('Logout error:', error);
        // Still logout locally even if server call fails
        removeToken();
        showLogin();
    } finally {
        setLoading(button, false);
    }
}

// Event listeners
document.getElementById('register-btn').addEventListener('click', register);
document.getElementById('login-btn').addEventListener('click', login);
document.getElementById('logout-btn').addEventListener('click', logout);
document.getElementById('show-register').addEventListener('click', (e) => {
    e.preventDefault();
    showRegister();
});
document.getElementById('show-login').addEventListener('click', (e) => {
    e.preventDefault();
    showLogin();
});

// Handle Enter key
document.getElementById('register-username').addEventListener('keypress', (e) => {
    if (e.key === 'Enter') register();
});
document.getElementById('register-displayname').addEventListener('keypress', (e) => {
    if (e.key === 'Enter') register();
});
document.getElementById('login-username').addEventListener('keypress', (e) => {
    if (e.key === 'Enter') login();
});

// Check authentication on load
checkAuth();
