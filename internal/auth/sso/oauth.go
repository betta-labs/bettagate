package sso

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/betta-labs/bettagate/internal/provider"
)

type UserProfile struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type OAuthProvider interface {
	Name() string
	GetAuthURL(state, redirectURI string) string
	ExchangeCode(ctx context.Context, code, redirectURI string) (*UserProfile, error)
}

// GitHubOAuthProvider implements GitHub OAuth2 authentication.
type GitHubOAuthProvider struct {
	ClientID     string
	ClientSecret string
	HTTPClient   *http.Client
}

func NewGitHubOAuthProvider(clientID, clientSecret string) *GitHubOAuthProvider {
	return &GitHubOAuthProvider{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		HTTPClient:   provider.GetSharedHTTPClient(),
	}
}

func (g *GitHubOAuthProvider) Name() string {
	return "github"
}

func (g *GitHubOAuthProvider) GetAuthURL(state, redirectURI string) string {
	params := url.Values{}
	params.Set("client_id", g.ClientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", state)
	params.Set("scope", "user:email read:user")
	return "https://github.com/login/oauth/authorize?" + params.Encode()
}

func (g *GitHubOAuthProvider) ExchangeCode(ctx context.Context, code, redirectURI string) (*UserProfile, error) {
	// Exchange code for token
	tokenURL := "https://github.com/login/oauth/access_token"
	vals := url.Values{}
	vals.Set("client_id", g.ClientID)
	vals.Set("client_secret", g.ClientSecret)
	vals.Set("code", code)
	vals.Set("redirect_uri", redirectURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(vals.Encode()))
	if err != nil {
		return nil, fmt.Errorf("github oauth: failed to build token req: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github oauth: token exchange failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(bodyBytes, &tokenResp); err != nil || tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("github oauth: token exchange error: %s", string(bodyBytes))
	}

	// Fetch user details
	userReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	userReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	userReq.Header.Set("Accept", "application/json")

	userResp, err := g.HTTPClient.Do(userReq)
	if err != nil {
		return nil, fmt.Errorf("github oauth: fetch user failed: %w", err)
	}
	defer userResp.Body.Close()

	userBytes, _ := io.ReadAll(userResp.Body)
	var ghUser struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		AvatarURL string `json:"avatar_url"`
	}
	_ = json.Unmarshal(userBytes, &ghUser)

	email := ghUser.Email
	if email == "" {
		email = fmt.Sprintf("%s@users.noreply.github.com", ghUser.Login)
	}
	name := ghUser.Name
	if name == "" {
		name = ghUser.Login
	}

	return &UserProfile{
		ID:        fmt.Sprintf("%d", ghUser.ID),
		Email:     email,
		Name:      name,
		AvatarURL: ghUser.AvatarURL,
	}, nil
}
