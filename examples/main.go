package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"simple-entraid/auth"
)

var provider *auth.Provider
var clientCredentialsProvider *auth.ClientCredentialsProvider

func main() {
	authConf := &auth.AuthConfig{
		TenantID:     "1cb12204-c25e-4c16-af27-444fcaa83376",
		ClientID:     "f9221e26-8bea-4287-8a59-532068188a22",
		ClientSecret: "PnM8Q~PBikiTvYFWZZn.VZEaSPmjnCFZnxyXxcnJ",
		RedirectURL:  "http://localhost:8080/callback",
	}
	provider = auth.NewProvider(authConf)
	clientCredentialsProvider = auth.NewClientCredentialsProvider(authConf)

	http.HandleFunc("/", handleHome)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/callback", handleCallback)
	http.HandleFunc("/clientcredentials", handleClientCredentials)

	log.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)

	// Use the authorization code that is pushed to the redirect
	// URL. Exchange will do the handshake to retrieve the
	// initial access token. The HTTP Client returned by
	// conf.Client will refresh the token as necessary.
	/*var code string
	if _, err := fmt.Scan(&code); err != nil {
		log.Fatal(err)
	}
	tok, err := conf.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		log.Fatal(err)
	}

	client := conf.Client(ctx, tok)
	client.Get("...") */
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	html := `
		<html>
		<body>
			<h1>Auth Test</h1>
			<a href="/login">Login with Microsoft</a>
			<br>
			<a href="/clientcredentials">Client Credentials Flow</a>
		</body>
		</html>
	`
	fmt.Fprint(w, html)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	url := provider.GetAuthURL("client_credentials")
	log.Printf("Visit the URL for the auth dialog: %v", url)
	provider.Redirect(w, r, url)

	/*
		token, err := provider.Exchange(ctx, url)
		if err != nil {
			log.Fatal(err)
		} else {
			client := provider.Client(ctx, token)
			resp, err := client.O2client.Get("https://graph.microsoft.com/v1.0/me")
			if err != nil {
				log.Fatal(err)
			}
			defer resp.Body.Close()
			// Handle the response...
		}
	*/
}

func handleCallback(w http.ResponseWriter, r *http.Request) {
	// Get code and state from URL
	code := r.URL.Query().Get("code")

	// Exchange code for tokens
	ctx := context.Background()
	token, err := provider.Exchange(ctx, code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get tokens: %v", err), http.StatusInternalServerError)
		return
	}

	// Use the token
	client := provider.Client(ctx, token)
	resp, err := client.O2client.Get("https://graph.microsoft.com/v1.0/me")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	} else {
		html := fmt.Sprintf(`
		<html>
		<body>
			<h1>Success!</h1>
			<p>%s</p>
			<br>
			<a href="/">Back</a>
		</body>
		</html>
	`, resp.Status)

		fmt.Fprint(w, html)
	}
	defer resp.Body.Close()

	// Handle the response...
}

func handleClientCredentials(w http.ResponseWriter, r *http.Request) {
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

	// ============================================
	// METHOD 1: Read the response body as string
	// ============================================
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read response: %v", err), http.StatusInternalServerError)
		return
	}
	bodyString := string(bodyBytes)

	// Log to console for debugging
	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Response Body: %s\n", bodyString)

	// ============================================
	// METHOD 2: Parse JSON response (if it's JSON)
	// ============================================

	// First, read the body again (or use bodyBytes from above)
	var jsonResponse map[string]interface{}
	err = json.Unmarshal(bodyBytes, &jsonResponse)
	if err != nil {
		// Not JSON or malformed JSON
		fmt.Printf("Response is not JSON: %v\n", err)
		// Show the raw body instead
		html := fmt.Sprintf(`
			<html>
			<body>
				<h1>Client Credentials Flow</h1>
				<h2>Status: %s</h2>
				<h3>Raw Response:</h3>
				<pre>%s</pre>
				<br>
				<a href="/">Back</a>
			</body>
			</html>
		`, resp.Status, bodyString)
		fmt.Fprint(w, html)
		return
	}

	// Pretty print JSON
	prettyJSON, _ := json.MarshalIndent(jsonResponse, "", "  ")
	fmt.Printf("Parsed JSON:\n%s\n", string(prettyJSON))

	// ============================================
	// METHOD 3: Display nicely formatted response
	// ============================================
	html := fmt.Sprintf(`
		<html>
		<head>
			<style>
				body { font-family: monospace; padding: 20px; }
				pre { background: #f4f4f4; padding: 15px; border-radius: 5px; overflow-x: auto; }
				.status-ok { color: green; }
				.status-error { color: red; }
			</style>
		</head>
		<body>
			<h1>Client Credentials Flow</h1>
			<h2 class="%s">Status: %d %s</h2>
			<h3>Response:</h3>
			<pre>%s</pre>
			<br>
			<a href="/">Back</a>
		</body>
		</html>
	`, getStatusClass(resp.StatusCode), resp.StatusCode, resp.Status, string(prettyJSON))

	fmt.Fprint(w, html)
}

func getStatusClass(statusCode int) string {
	if statusCode >= 200 && statusCode < 300 {
		return "status-ok"
	}
	return "status-error"
}
