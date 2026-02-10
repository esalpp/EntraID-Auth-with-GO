package auth

import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/oauth2/clientcredentials"
)

type ClientCredentialsProvider struct {
	c2config *clientcredentials.Config
}

func NewClientCredentialsProvider(config *AuthConfig) *ClientCredentialsProvider {
	return &ClientCredentialsProvider{
		c2config: &clientcredentials.Config{
			ClientID:     config.ClientID,
			ClientSecret: config.ClientSecret,
			TokenURL:     fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", config.TenantID),
			Scopes:       []string{"https://graph.microsoft.com/.default"},
		},
	}
}

func (p *ClientCredentialsProvider) GetClient(ctx context.Context) (*http.Client, error) {
	return p.c2config.Client(ctx), nil
}
