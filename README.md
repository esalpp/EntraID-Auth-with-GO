# EntraID Auth with Go

A lightweight Microsoft Entra ID (Azure AD) authentication library for Go. Handles OAuth2 authentication and gives you an authenticated HTTP client — supporting both the Authorization Code and Client Credentials flows. The example app demonstrates Microsoft Graph API calls but the library works with any API protected by Entra ID.

## What's in this repo

```
auth/
├── provider.go                 # Authorization Code Flow (3-legged OAuth)
└── clientcredentialsProvider.go # Client Credentials Flow

examples/
├── main.go                     # Example web app
└── response.go                 # HTTP response helpers
```

**`auth` package** — the library itself. Wraps `golang.org/x/oauth2` to provide a clean interface for both Entra ID authentication flows.

**`examples`** — a minimal web app that lets you test both flows in the browser. Enter your Azure credentials through the UI, run either flow, and see the live token expiry.

## Flows supported

### Authorization Code Flow (3-legged)
The user is redirected to Microsoft to log in and consent. Your app receives a token scoped to that user. Used for accessing data on behalf of a user.

```
User → Your App → Microsoft Login → Your App (with token)
```

### Client Credentials Flow
No user involved. Your app authenticates as itself using a client secret. Used for background jobs or accessing application-level data.

```
Your App → Microsoft (client secret) → Your App (with token)
```

## Usage

### Authorization Code Flow

```go
import "github.com/esalpp/EntraID-Auth-with-GO/auth"

provider := auth.NewProvider(&auth.AuthConfig{
    TenantID:     "your-tenant-id",
    ClientID:     "your-client-id",
    ClientSecret: "your-client-secret",
    RedirectURL:  "http://localhost:8080/callback",
})

// 1. Redirect user to Microsoft login
authURL := provider.GetAuthURL("state")
http.Redirect(w, r, authURL, http.StatusFound)

// 2. Exchange the code you get back
token, err := provider.Exchange(ctx, code)

// 3. Make authenticated requests
client := provider.Client(ctx, token)
resp, err := client.O2client.Get("https://graph.microsoft.com/v1.0/me")
```

### Client Credentials Flow

```go
provider := auth.NewClientCredentialsProvider(&auth.AuthConfig{
    TenantID:     "your-tenant-id",
    ClientID:     "your-client-id",
    ClientSecret: "your-client-secret",
})

// Get an HTTP client with token automatically attached
client, err := provider.GetClient(ctx)
resp, err := client.Get("https://graph.microsoft.com/v1.0/users")

// Or get the token directly (e.g. to inspect expiry)
token, err := provider.GetToken(ctx)
fmt.Println(token.O2token.Expiry)
```

## Running the example app

### 1. Prerequisites

- Go 1.21+
- A Microsoft Entra ID app registration ([how to set one up](#azure-setup))

### 2. Clone and run

```bash
git clone https://github.com/esalpp/EntraID-Auth-with-GO.git
cd EntraID-Auth-with-GO/examples
go run .
```

### 3. Open the app

Visit `http://localhost:8080`, enter your credentials, and choose a flow.

The app will:
- Show the config form until credentials are entered
- Display token expiry for each flow on the home page
- Skip re-authentication if the token is still valid
- Reset everything with the Reset link

## Azure Setup

1. Go to [Azure Portal](https://portal.azure.com) → **Microsoft Entra ID** → **App registrations** → **New registration**
2. Set a name, then set the redirect URI to `http://localhost:8080/callback` (platform: Web)
3. After registering, note down the **Tenant ID** and **Client (Application) ID** from the Overview page
4. Go to **Certificates & secrets** → **New client secret** → copy the value immediately

**For Authorization Code Flow**, add delegated permissions under **API permissions** → **Microsoft Graph**:
- `profile`, `User.Read`

**For Client Credentials Flow**, add application permissions:
- `User.Read.All` (requires admin consent)

## Requirements

```
golang.org/x/oauth2
```
