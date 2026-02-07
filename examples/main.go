package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"simple-entraid/auth"
)

var provider *auth.Provider

func main() {
	authConf := &auth.AuthConfig{
		TenantID:     "1cb12204-c25e-4c16-af27-444fcaa83376",
		ClientID:     "f9221e26-8bea-4287-8a59-532068188a22",
		ClientSecret: "PnM8Q~PBikiTvYFWZZn.VZEaSPmjnCFZnxyXxcnJ",
		RedirectURL:  "http://localhost:8080/callback",
	}
	provider = auth.NewProvider(authConf)

	http.HandleFunc("/", handleHome)
	http.HandleFunc("/login", handleLogin)
	http.HandleFunc("/callback", handleCallback)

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
