package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"simple-entraid/auth"
)

var provider *auth.Provider
var clientCredentialsProvider *auth.ClientCredentialsProvider

func main() {
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/configure", handleConfigure)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/callback", handleCallback)
	http.HandleFunc("/clientcredentials", handleClientCredentials)
	http.HandleFunc("/reset", handleReset)

	log.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	// Not configured yet - show the config form
	if provider == nil {
		html := `
			<html>
			<body>
				<h1>Configure Entra ID</h1>
				<form action="/configure" method="POST">
					<label>Tenant ID</label><br>
					<input type="text" name="tenant_id" style="width:400px"><br><br>

					<label>Client(Application) ID</label><br>
					<input type="text" name="client_id" style="width:400px"><br><br>

					<label>Client(Application) Secret</label><br>
					<input type="password" name="client_secret" style="width:400px"><br><br>

					<p>Choose which flow to test:</p>
					<button type="submit" name="flow" value="auth_code">
						Authorization Code Flow (3-legged)
					</button>
					&nbsp;
					<button type="submit" name="flow" value="client_credentials">
						Client Credentials Flow
					</button>
				</form>
			</body>
			</html>
		`
		fmt.Fprint(w, html)
		return
	}

	// Configured — show both options
	html := `
		<html>
		<body>
			<h1>Auth Test</h1>

			<h3>Authorization Code Flow (3-legged)</h3>
			<p>User logs in and grants permission. Accesses data on their behalf.</p>
			<a href="/login">Login with Microsoft</a>

			<br><br><hr>

			<h3>Client Credentials Flow</h3>
			<p>App acts as itself. No user login. Accesses application-level data.</p>
			<a href="/clientcredentials">Run Client Credentials</a>

			<br><br><hr>
			<a href="/reset">Reset Configuration</a>
		</body>
		</html>
	`
	fmt.Fprint(w, html)
}

func handleConfigure(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	tenantID := r.FormValue("tenant_id")
	clientID := r.FormValue("client_id")
	clientSecret := r.FormValue("client_secret")
	flow := r.FormValue("flow") // which button was clicked

	if tenantID == "" || clientID == "" || clientSecret == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	authConf := &auth.AuthConfig{
		TenantID:     tenantID,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  callbackURL(r),
	}

	// Both providers share the same config
	provider = auth.NewProvider(authConf)
	clientCredentialsProvider = auth.NewClientCredentialsProvider(authConf)

	// Go directly to the chosen flow instead of making the user click again
	switch flow {
	case "auth_code":
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	case "client_credentials":
		http.Redirect(w, r, "/clientcredentials", http.StatusSeeOther)
	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if provider == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	url := provider.GetAuthURL("state")
	provider.Redirect(w, r, url)
}

func handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")

	ctx := context.Background()
	token, err := provider.Exchange(ctx, code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get tokens: %v", err), http.StatusInternalServerError)
		return
	}

	client := provider.Client(ctx, token)
	resp, err := client.O2client.Get("https://graph.microsoft.com/v1.0/me")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	bodyBytes, err := ReadResponseBody(resp)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read response body: %v", err), http.StatusInternalServerError)
		return
	}

	RenderResponse(w, resp.StatusCode, bodyBytes)
}

func handleClientCredentials(w http.ResponseWriter, r *http.Request) {
	if clientCredentialsProvider == nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	ctx := context.Background()
	client, err := clientCredentialsProvider.GetClient(ctx)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get client: %v", err), http.StatusInternalServerError)
		return
	}

	resp, err := client.Get("https://graph.microsoft.com/v1.0/users")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	bodyBytes, err := ReadResponseBody(resp)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read response body: %v", err), http.StatusInternalServerError)
		return
	}

	RenderResponse(w, resp.StatusCode, bodyBytes)
}

// handleReset clears providers so the config form shows again
func handleReset(w http.ResponseWriter, r *http.Request) {
	provider = nil
	clientCredentialsProvider = nil
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func callbackURL(r *http.Request) string {
    scheme := "http"
    if r.TLS != nil {
        scheme = "https"
    }
    return scheme + "://" + r.Host + "/callback"
}
