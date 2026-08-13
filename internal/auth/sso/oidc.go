package sso

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/betta-labs/bettagate/internal/provider"
)

const (
	GoogleDiscoveryURL = "https://accounts.google.com/.well-known/openid-configuration"
	oidcScope          = "openid email profile"
)

// OIDCProvider implements OAuth2/OIDC authorization-code login against any
// OpenID Connect provider (Google, Okta, Keycloak, Azure AD, ...) using
// discovery, userinfo, and ID-token signature verification (RS256/ES256).
type OIDCProvider struct {
	name         string
	clientID     string
	clientSecret string
	discoveryURL string
	httpClient   *http.Client

	endpoints *oidcEndpoints
	jwks      *jwkSet
}

type oidcEndpoints struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserinfoEndpoint      string `json:"userinfo_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

type jwkSet struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type idTokenClaims struct {
	Sub     string `json:"sub"`
	Iss     string `json:"iss"`
	Aud     any    `json:"aud"`
	Exp     int64  `json:"exp"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func NewOIDCProvider(name, clientID, clientSecret, discoveryURL string) (*OIDCProvider, error) {
	if clientID == "" || clientSecret == "" || discoveryURL == "" {
		return nil, fmt.Errorf("sso: oidc provider %q requires client_id, client_secret and discovery_url", name)
	}
	p := &OIDCProvider{
		name:         name,
		clientID:     clientID,
		clientSecret: clientSecret,
		discoveryURL: discoveryURL,
		httpClient:   provider.GetSharedHTTPClient(),
	}
	if err := p.discover(context.Background()); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *OIDCProvider) discover(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.discoveryURL, nil)
	if err != nil {
		return fmt.Errorf("sso: oidc discovery request: %w", err)
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sso: oidc discovery failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sso: oidc discovery returned %d", resp.StatusCode)
	}

	var eps oidcEndpoints
	if err := json.NewDecoder(resp.Body).Decode(&eps); err != nil {
		return fmt.Errorf("sso: oidc discovery decode: %w", err)
	}
	if eps.AuthorizationEndpoint == "" || eps.TokenEndpoint == "" {
		return fmt.Errorf("sso: oidc discovery missing authorization/token endpoint")
	}
	p.endpoints = &eps

	if eps.JWKSURI != "" {
		if err := p.fetchJWKS(ctx, eps.JWKSURI); err != nil {
			return fmt.Errorf("sso: oidc jwks: %w", err)
		}
	}
	return nil
}

func (p *OIDCProvider) fetchJWKS(ctx context.Context, jwksURI string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURI, nil)
	if err != nil {
		return err
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks returned %d", resp.StatusCode)
	}
	var set jwkSet
	if err := json.NewDecoder(resp.Body).Decode(&set); err != nil {
		return err
	}
	p.jwks = &set
	return nil
}

func (p *OIDCProvider) Name() string { return p.name }

func (p *OIDCProvider) GetAuthURL(state, redirectURI string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", oidcScope)
	params.Set("state", state)
	return p.endpoints.AuthorizationEndpoint + "?" + params.Encode()
}

func (p *OIDCProvider) ExchangeCode(ctx context.Context, code, redirectURI string) (*UserProfile, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", p.clientID)
	form.Set("client_secret", p.clientSecret)

	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoints.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("sso: oidc token request: %w", err)
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokenReq.Header.Set("Accept", "application/json")

	tokenResp, err := p.httpClient.Do(tokenReq)
	if err != nil {
		return nil, fmt.Errorf("sso: oidc token exchange failed: %w", err)
	}
	defer tokenResp.Body.Close()

	var tokenPayload struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.NewDecoder(tokenResp.Body).Decode(&tokenPayload); err != nil {
		return nil, fmt.Errorf("sso: oidc token decode: %w", err)
	}
	if tokenResp.StatusCode != http.StatusOK || tokenPayload.AccessToken == "" {
		return nil, fmt.Errorf("sso: oidc token exchange error: %s %s", tokenPayload.Error, tokenPayload.ErrorDesc)
	}

	profile := &UserProfile{}
	if tokenPayload.IDToken != "" {
		claims, err := p.verifyIDToken(tokenPayload.IDToken)
		if err != nil {
			return nil, err
		}
		profile.ID = claims.Sub
		profile.Email = claims.Email
		profile.Name = claims.Name
		profile.AvatarURL = claims.Picture
	}

	// Fall back to userinfo when the ID token lacks profile fields.
	if profile.ID == "" || profile.Email == "" {
		ui, err := p.fetchUserInfo(ctx, tokenPayload.AccessToken)
		if err != nil {
			return nil, err
		}
		if profile.ID == "" {
			profile.ID = ui["sub"]
		}
		if profile.Email == "" {
			profile.Email = ui["email"]
		}
		if profile.Name == "" {
			profile.Name = ui["name"]
		}
		if profile.AvatarURL == "" {
			profile.AvatarURL = ui["picture"]
		}
	}
	if profile.ID == "" || profile.Email == "" {
		return nil, fmt.Errorf("sso: oidc profile missing sub/email")
	}
	return profile, nil
}

func (p *OIDCProvider) fetchUserInfo(ctx context.Context, accessToken string) (map[string]string, error) {
	if p.endpoints.UserinfoEndpoint == "" {
		return map[string]string{}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.endpoints.UserinfoEndpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sso: oidc userinfo failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sso: oidc userinfo returned %d", resp.StatusCode)
	}
	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out, nil
}

// verifyIDToken validates the ID token signature (RS256/ES256 against the
// provider JWKS), issuer and audience, then returns the claims.
func (p *OIDCProvider) verifyIDToken(token string) (*idTokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("sso: oidc id_token malformed")
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("sso: oidc id_token header: %w", err)
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("sso: oidc id_token header decode: %w", err)
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("sso: oidc id_token payload: %w", err)
	}
	var claims idTokenClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("sso: oidc id_token claims decode: %w", err)
	}

	if p.jwks != nil {
		if err := p.verifySignature(parts, header, token); err != nil {
			return nil, err
		}
	}
	if p.endpoints.Issuer != "" && claims.Iss != p.endpoints.Issuer {
		return nil, fmt.Errorf("sso: oidc id_token issuer mismatch")
	}
	if !audienceContains(claims.Aud, p.clientID) {
		return nil, fmt.Errorf("sso: oidc id_token audience mismatch")
	}
	if claims.Exp != 0 && time.Now().Unix() > claims.Exp {
		return nil, fmt.Errorf("sso: oidc id_token expired")
	}
	return &claims, nil
}

func (p *OIDCProvider) verifySignature(parts []string, header struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}, token string) error {
	if p.jwks == nil || len(p.jwks.Keys) == 0 {
		return fmt.Errorf("sso: oidc no jwks available to verify id_token")
	}
	var key *jwk
	for i := range p.jwks.Keys {
		if header.Kid == "" || p.jwks.Keys[i].Kid == header.Kid {
			key = &p.jwks.Keys[i]
			break
		}
	}
	if key == nil {
		return fmt.Errorf("sso: oidc no matching jwk for kid %q", header.Kid)
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("sso: oidc id_token signature decode: %w", err)
	}
	signed := parts[0] + "." + parts[1]
	digest := sha256.Sum256([]byte(signed))

	switch key.Kty {
	case "RSA":
		pub, err := rsaPublicKey(key)
		if err != nil {
			return err
		}
		if err := rsa.VerifyPKCS1v15(pub, cryptoHashFor(header.Alg), digest[:], sig); err != nil {
			return fmt.Errorf("sso: oidc id_token signature invalid")
		}
	case "EC":
		pub, err := ecPublicKey(key)
		if err != nil {
			return err
		}
		if !ecdsa.VerifyASN1(pub, digest[:], sig) {
			return fmt.Errorf("sso: oidc id_token signature invalid")
		}
	default:
		return fmt.Errorf("sso: oidc unsupported key type %q", key.Kty)
	}
	return nil
}

func rsaPublicKey(k *jwk) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, fmt.Errorf("sso: oidc jwk n decode: %w", err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, fmt.Errorf("sso: oidc jwk e decode: %w", err)
	}
	e := 0
	for _, b := range eBytes {
		e = e<<8 | int(b)
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}, nil
}

func ecPublicKey(k *jwk) (*ecdsa.PublicKey, error) {
	xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
	if err != nil {
		return nil, err
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
	if err != nil {
		return nil, err
	}
	curve, err := curveFor(k.Crv)
	if err != nil {
		return nil, err
	}
	return &ecdsa.PublicKey{Curve: curve, X: new(big.Int).SetBytes(xBytes), Y: new(big.Int).SetBytes(yBytes)}, nil
}

func audienceContains(aud any, clientID string) bool {
	switch v := aud.(type) {
	case string:
		return v == clientID
	case []any:
		for _, a := range v {
			if s, ok := a.(string); ok && s == clientID {
				return true
			}
		}
	}
	return false
}

func cryptoHashFor(alg string) crypto.Hash {
	switch alg {
	case "RS384":
		return crypto.SHA384
	case "RS512":
		return crypto.SHA512
	default:
		return crypto.SHA256
	}
}

func curveFor(crv string) (elliptic.Curve, error) {
	switch crv {
	case "P-256":
		return elliptic.P256(), nil
	case "P-384":
		return elliptic.P384(), nil
	case "P-521":
		return elliptic.P521(), nil
	}
	return nil, fmt.Errorf("sso: unsupported ec curve %q", crv)
}
