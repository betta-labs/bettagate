package sso

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type JWTClaims struct {
	Sub   string `json:"sub"`   // User ID
	Email string `json:"email"` // User Email
	Name  string `json:"name"`  // User Name
	Role  string `json:"role"`  // Global Role
	Exp   int64  `json:"exp"`   // Expiration Epoch
}

func GenerateJWT(userID, email, name, role, masterSecret string, ttl time.Duration) (string, error) {
	if masterSecret == "" {
		masterSecret = "bettagate-default-secret-key-32bytes!"
	}

	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := JWTClaims{
		Sub:   userID,
		Email: email,
		Name:  name,
		Role:  role,
		Exp:   time.Now().Add(ttl).Unix(),
	}
	claimsBytes, _ := json.Marshal(claims)
	payload := base64.RawURLEncoding.EncodeToString(claimsBytes)

	unsignedToken := header + "." + payload

	h := hmac.New(sha256.New, []byte(masterSecret))
	h.Write([]byte(unsignedToken))
	signature := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	return unsignedToken + "." + signature, nil
}

func ValidateJWT(tokenStr, masterSecret string) (*JWTClaims, error) {
	if masterSecret == "" {
		masterSecret = "bettagate-default-secret-key-32bytes!"
	}

	parts := strings.Split(tokenStr, ".")
	if len(parts) != 3 {
		return nil, errors.New("sso: invalid token format")
	}

	unsignedToken := parts[0] + "." + parts[1]
	h := hmac.New(sha256.New, []byte(masterSecret))
	h.Write([]byte(unsignedToken))
	expectedSig := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return nil, errors.New("sso: invalid token signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("sso: invalid payload encoding: %w", err)
	}

	var claims JWTClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("sso: failed to parse claims: %w", err)
	}

	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("sso: session token expired")
	}

	return &claims, nil
}

func SetSessionCookie(w http.ResponseWriter, tokenStr string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "bg_session",
		Value:    tokenStr,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 7, // 7 Days
	})
}

func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "bg_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}
