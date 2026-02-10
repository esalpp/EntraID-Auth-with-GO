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
		bodyBytes, err := ReadResponseBody(resp)
		if err != nil {
			fmt.Errorf("Failed to read response body: %v", err)
			return
		}
		RenderResponse(w, resp.StatusCode, bodyBytes)

	}
	defer resp.Body.Close()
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

	bodyBytes, err := ReadResponseBody(resp)
	if err != nil {
		fmt.Errorf("Failed to read response body: %v", err)
		return
	}
	RenderResponse(w, resp.StatusCode, bodyBytes)
}
