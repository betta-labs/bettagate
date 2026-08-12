package bedrock

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	awsService = "bedrock"
	awsScheme  = "AWS4-HMAC-SHA256"
	awsTerm    = "aws4_request"
)

// signRequest applies AWS Signature Version 4 to an outbound Bedrock request.
// The payload is the raw request body (used for the content-sha256 header and
// canonical request hash). An optional session token is sent as
// x-amz-security-token and included in the signed headers.
func signRequest(req *http.Request, payload []byte, region, accessKey, secretKey, sessionToken string, now time.Time) error {
	amzDate := now.UTC().Format("20060102T150405Z")
	payloadHash := sha256Hex(payload)

	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	if sessionToken != "" {
		req.Header.Set("x-amz-security-token", sessionToken)
	}

	signedNames := []string{"host", "x-amz-content-sha256", "x-amz-date"}
	if sessionToken != "" {
		signedNames = append(signedNames, "x-amz-security-token")
	}
	return signV4(req, payload, region, awsService, accessKey, secretKey, signedNames, now)
}

// signV4 is the core SigV4 signer: it signs exactly the provided header names
// (values read from the request headers plus the URL host). This keeps the
// implementation verifiable against the official AWS test vectors while
// letting Bedrock-specific headers (x-amz-content-sha256) be included.
func signV4(req *http.Request, payload []byte, region, service, accessKey, secretKey string, signedNames []string, now time.Time) error {
	if req == nil || req.URL == nil {
		return fmt.Errorf("bedrock: cannot sign nil request")
	}
	if region == "" {
		region = "us-east-1"
	}

	amzDate := now.UTC().Format("20060102T150405Z")
	dateStamp := now.UTC().Format("20060102")
	payloadHash := sha256Hex(payload)

	headersToSign := append([]string{}, signedNames...)
	sort.Strings(headersToSign)

	canonicalHeaders := ""
	for _, name := range headersToSign {
		var value string
		if name == "host" {
			value = req.URL.Host
			if value == "" {
				value = req.Host
			}
		} else {
			value = req.Header.Get(name)
		}
		canonicalHeaders += name + ":" + strings.TrimSpace(value) + "\n"
	}
	signedHeaders := strings.Join(headersToSign, ";")

	canonicalRequest := strings.Join([]string{
		req.Method,
		canonicalURI(req),
		canonicalQuery(req),
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	scope := dateStamp + "/" + region + "/" + service + "/" + awsTerm
	stringToSign := strings.Join([]string{
		awsScheme,
		amzDate,
		scope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signingKey := hmacSHA256([]byte("AWS4"+secretKey), dateStamp)
	signingKey = hmacSHA256(signingKey, region)
	signingKey = hmacSHA256(signingKey, service)
	signingKey = hmacSHA256(signingKey, awsTerm)
	signature := hex.EncodeToString(hmacSHA256(signingKey, stringToSign))

	req.Header.Set("Authorization", fmt.Sprintf(
		"%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		awsScheme, accessKey, scope, signedHeaders, signature,
	))
	return nil
}

func canonicalURI(req *http.Request) string {
	path := req.URL.EscapedPath()
	if path == "" {
		return "/"
	}
	return path
}

func canonicalQuery(req *http.Request) string {
	if req.URL.RawQuery == "" {
		return ""
	}
	values := req.URL.Query()
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, escapeQuery(k)+"="+escapeQuery(values[k][0]))
	}
	return strings.Join(parts, "&")
}

func escapeQuery(s string) string {
	// AWS canonical query encoding: RFC 3986 (unreserved chars unescaped).
	const upperhex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(upperhex[c>>4])
		b.WriteByte(upperhex[c&0xf])
	}
	return b.String()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(data))
	return h.Sum(nil)
}
