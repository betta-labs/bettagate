package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/auth/sso"
	"github.com/betta-labs/bettagate/internal/gateway/normalize"
	"github.com/betta-labs/bettagate/internal/repository/postgres"
	"github.com/go-chi/chi/v5"
)

type SSOHandler struct {
	userRepo     *postgres.UserRepository
	masterSecret string
	providers    map[string]sso.OAuthProvider
	defaultRole  string
}

func NewSSOHandler(userRepo *postgres.UserRepository, masterSecret string) *SSOHandler {
	providers := make(map[string]sso.OAuthProvider)
	defaultRole := strings.TrimSpace(os.Getenv("BG_SSO_DEFAULT_ROLE"))
	if defaultRole == "" {
		defaultRole = "admin"
	}

	// Register GitHub OAuth if configured
	ghClientID := os.Getenv("BG_SSO_GITHUB_CLIENT_ID")
	ghSecret := os.Getenv("BG_SSO_GITHUB_CLIENT_SECRET")
	if ghClientID != "" && ghSecret != "" {
		gh := sso.NewGitHubOAuthProvider(ghClientID, ghSecret)
		providers["github"] = gh
	}

	// Google (OpenID Connect).
	if googleID := os.Getenv("BG_SSO_GOOGLE_CLIENT_ID"); googleID != "" {
		googleSecret := os.Getenv("BG_SSO_GOOGLE_CLIENT_SECRET")
		if googleSecret != "" {
			if gp, err := sso.NewOIDCProvider("google", googleID, googleSecret, sso.GoogleDiscoveryURL); err == nil {
				providers["google"] = gp
			} else {
				log.Printf("sso: google provider disabled: %v", err)
			}
		}
	}

	// Generic OpenID Connect provider (Okta, Keycloak, Azure AD, ...).
	if discoveryURL := os.Getenv("BG_SSO_OIDC_DISCOVERY_URL"); discoveryURL != "" {
		oidcID := os.Getenv("BG_SSO_OIDC_CLIENT_ID")
		oidcSecret := os.Getenv("BG_SSO_OIDC_CLIENT_SECRET")
		if oidcID != "" && oidcSecret != "" {
			if op, err := sso.NewOIDCProvider("oidc", oidcID, oidcSecret, discoveryURL); err == nil {
				providers["oidc"] = op
			} else {
				log.Printf("sso: oidc provider disabled: %v", err)
			}
		}
	}

	return &SSOHandler{
		userRepo:     userRepo,
		masterSecret: masterSecret,
		providers:    providers,
		defaultRole:  defaultRole,
	}
}

func (h *SSOHandler) ListProviders(w http.ResponseWriter, r *http.Request) {
	list := make([]map[string]string, 0)
	for name := range h.providers {
		list = append(list, map[string]string{"name": name, "id": name})
	}
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"data": list})
}

func (h *SSOHandler) Login(w http.ResponseWriter, r *http.Request) {
	providerName := chi.URLParam(r, "provider")
	p, ok := h.providers[providerName]
	if !ok {
		// Mock SSO provider for development/testing if no real OAuth credentials are set
		if providerName == "mock" || len(h.providers) == 0 {
			h.mockSSOLogin(w, r)
			return
		}
		normalize.WriteError(w, r, http.StatusNotFound, "not_found", "sso provider not configured", "provider_not_found")
		return
	}

	state := generateRandomState()
	http.SetCookie(w, &http.Cookie{
		Name:     "bg_sso_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   300, // 5 Minutes
	})

	redirectURI := getRedirectURI(r, providerName)
	authURL := p.GetAuthURL(state, redirectURI)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *SSOHandler) Callback(w http.ResponseWriter, r *http.Request) {
	providerName := chi.URLParam(r, "provider")
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	stateCookie, err := r.Cookie("bg_sso_state")
	if err != nil || stateCookie.Value == "" || stateCookie.Value != state {
		normalize.WriteError(w, r, http.StatusBadRequest, "invalid_request_error", "invalid or expired CSRF state token", "invalid_state")
		return
	}

	p, ok := h.providers[providerName]
	if !ok {
		normalize.WriteError(w, r, http.StatusNotFound, "not_found", "sso provider not found", "provider_not_found")
		return
	}

	redirectURI := getRedirectURI(r, providerName)
	profile, err := p.ExchangeCode(r.Context(), code, redirectURI)
	if err != nil {
		normalize.WriteError(w, r, http.StatusBadRequest, "auth_error", err.Error(), "oauth_exchange_failed")
		return
	}

	// Check domain restriction if configured
	if allowedDomains := os.Getenv("BG_SSO_ALLOWED_DOMAINS"); allowedDomains != "" {
		allowed := false
		for _, domain := range strings.Split(allowedDomains, ",") {
			domain = strings.TrimSpace(domain)
			if strings.HasSuffix(profile.Email, "@"+domain) {
				allowed = true
				break
			}
		}
		if !allowed {
			normalize.WriteError(w, r, http.StatusForbidden, "auth_error", "email domain is not authorized for SSO access", "domain_restricted")
			return
		}
	}

	// Upsert User & OAuth Identity
	userObj, err := h.userRepo.UpsertUserWithRole(r.Context(), profile.Email, profile.Name, profile.AvatarURL, h.defaultRole)
	if err != nil {
		normalize.WriteError(w, r, http.StatusInternalServerError, "server_error", err.Error(), "user_upsert_failed")
		return
	}

	_ = h.userRepo.UpsertOAuthIdentity(r.Context(), userObj.ID, providerName, profile.ID, profile.Email)

	// Issue JWT Session Cookie
	tokenStr, _ := sso.GenerateJWT(userObj.ID, userObj.Email, userObj.Name, userObj.GlobalRole, h.masterSecret, 7*24*time.Hour)
	sso.SetSessionCookie(w, tokenStr)

	// Redirect to Web Console
	targetURL := os.Getenv("BG_WEB_URL")
	if targetURL == "" {
		targetURL = "http://localhost:3000"
	}
	http.Redirect(w, r, targetURL, http.StatusFound)
}

func (h *SSOHandler) Me(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("bg_session")
	if err != nil || cookie.Value == "" {
		normalize.WriteError(w, r, http.StatusUnauthorized, "invalid_request_error", "not logged in", "unauthorized")
		return
	}

	claims, err := sso.ValidateJWT(cookie.Value, h.masterSecret)
	if err != nil {
		sso.ClearSessionCookie(w)
		normalize.WriteError(w, r, http.StatusUnauthorized, "invalid_request_error", err.Error(), "unauthorized")
		return
	}

	normalize.WriteJSON(w, http.StatusOK, map[string]any{
		"user": claims,
	})
}

func (h *SSOHandler) Logout(w http.ResponseWriter, r *http.Request) {
	sso.ClearSessionCookie(w)
	normalize.WriteJSON(w, http.StatusOK, map[string]any{"status": "logged_out"})
}

func (h *SSOHandler) mockSSOLogin(w http.ResponseWriter, r *http.Request) {
	// Dev Mode Mock SSO Login
	email := "admin@bettagate.io"
	name := "BettaGate Admin"
	var userObjID string
	if h.userRepo != nil {
		u, err := h.userRepo.UpsertUser(r.Context(), email, name, "")
		if err == nil {
			userObjID = u.ID
		}
	}
	if userObjID == "" {
		userObjID = "mock-admin-uuid"
	}

	tokenStr, _ := sso.GenerateJWT(userObjID, email, name, "admin", h.masterSecret, 7*24*time.Hour)
	sso.SetSessionCookie(w, tokenStr)

	targetURL := os.Getenv("BG_WEB_URL")
	if targetURL == "" {
		targetURL = "http://localhost:3000"
	}
	http.Redirect(w, r, targetURL, http.StatusFound)
}

func generateRandomState() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func getRedirectURI(r *http.Request, providerName string) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "localhost:8081"
	}
	return fmt.Sprintf("%s://%s/api/v1/auth/callback/%s", scheme, host, providerName)
}
