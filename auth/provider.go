package auth

import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"
)

type AuthConfig struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type Provider struct {
	o2config   oauth2.Config
	o2verifier string
}

type Token struct {
	O2token *oauth2.Token
}

type Client struct {
	O2client *http.Client
}

func NewProvider(config *AuthConfig) *Provider {
	return &Provider{
		o2config: oauth2.Config{
			ClientID:     config.ClientID,
			ClientSecret: config.ClientSecret,
			RedirectURL:  config.RedirectURL,
			Scopes:       []string{"https://graph.microsoft.com/.default"},
			Endpoint: oauth2.Endpoint{
				AuthURL:  fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize", config.TenantID),
				TokenURL: fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", config.TenantID),
			},
		},
		o2verifier: oauth2.GenerateVerifier(),
	}
}

func (p *Provider) GetAuthURL(state string) string {
	url := p.o2config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(p.o2verifier))
	return url
}

func (p *Provider) Exchange(ctx context.Context, code string) (*Token, error) {
	o2token, err := p.o2config.Exchange(ctx, code, oauth2.VerifierOption(p.o2verifier))
	if err != nil {
		return nil, err
	}
	return &Token{O2token: o2token}, nil
}

func (p *Provider) Client(ctx context.Context, token *Token) *Client {
	return &Client{
		O2client: p.o2config.Client(ctx, token.O2token),
	}
}

func (p *Provider) Redirect(w http.ResponseWriter, r *http.Request, url string) {
	http.Redirect(w, r, url, http.StatusFound)
}
