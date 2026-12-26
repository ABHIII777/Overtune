package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	googleAuthEndpoint   = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenEndpoint  = "https://oauth2.googleapis.com/token"
	googleRevokeEndpoint = "https://oauth2.googleapis.com/revoke"
	googleJWKSEndpoint   = "https://www.googleapis.com/oauth2/v3/certs"
)

// DefaultGoogleClientID is the public Desktop/Installed App OAuth Client ID
// for Overtune (can still be overridden via OVERTUNE_GOOGLE_CLIENT_ID).
// Never embed a confidential client_secret in the desktop binary.
var DefaultGoogleClientID = "725299881529-gl2gaoqhkrv52ig45gm01kaaeqt2m9qb.apps.googleusercontent.com"

var (
	ErrOAuthNotConfigured = errors.New("Google OAuth client ID is not configured (set OVERTUNE_GOOGLE_CLIENT_ID)")
	ErrAuthCancelled      = errors.New("Google sign-in was cancelled")
	ErrInvalidIDToken     = errors.New("invalid Google OIDC ID token")
)

// PKCEPair holds the S256 verifier and challenge for Authorization Code Flow with PKCE.
type PKCEPair struct {
	Verifier  string
	Challenge string
}

// GeneratePKCE creates a cryptographically random 64-byte verifier and S256 challenge.
func GeneratePKCE() (PKCEPair, error) {
	buf := make([]byte, 48)
	if _, err := rand.Read(buf); err != nil {
		return PKCEPair{}, fmt.Errorf("generate pkce verifier: %w", err)
	}
	verifier := base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return PKCEPair{Verifier: verifier, Challenge: challenge}, nil
}

// GenerateRandomToken generates a URL-safe random token for state or nonce.
func GenerateRandomToken(numBytes int) (string, error) {
	if numBytes <= 0 {
		numBytes = 32
	}
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

var dotEnvOnce sync.Once

// LoadDotEnv loads key=value pairs from .env (cwd or executable directory)
// without overwriting variables already set in the process environment.
func LoadDotEnv() {
	dotEnvOnce.Do(func() {
		candidates := []string{".env"}
		if exe, err := os.Executable(); err == nil {
			dir := filepath.Dir(exe)
			candidates = append(candidates,
				filepath.Join(dir, ".env"),
				filepath.Join(dir, "..", "..", "..", ".env"),
			)
		}
		for _, p := range candidates {
			data, err := os.ReadFile(p)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				line = strings.TrimPrefix(line, "export ")
				idx := strings.IndexByte(line, '=')
				if idx <= 0 {
					continue
				}
				key := strings.TrimSpace(line[:idx])
				val := strings.TrimSpace(line[idx+1:])
				if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
					val = val[1 : len(val)-1]
				}
				if key != "" && os.Getenv(key) == "" {
					_ = os.Setenv(key, val)
				}
			}
			break
		}
	})
}

// ResolveGoogleClientID returns the configured OAuth Desktop Client ID (env takes precedence).
func ResolveGoogleClientID() string {
	LoadDotEnv()
	if v := strings.TrimSpace(os.Getenv("OVERTUNE_GOOGLE_CLIENT_ID")); v != "" {
		return v
	}
	return strings.TrimSpace(DefaultGoogleClientID)
}

// ResolveGoogleClientSecret returns an optional runtime-only client secret from
// OVERTUNE_GOOGLE_CLIENT_SECRET (never hardcoded in source). Google's Desktop/Web
// token endpoint requires this parameter when a client secret is attached to the client.
func ResolveGoogleClientSecret() string {
	LoadDotEnv()
	return strings.TrimSpace(os.Getenv("OVERTUNE_GOOGLE_CLIENT_SECRET"))
}

// DefaultGoogleTokenProxyURL points packaged releases at Overtune's server-side
// OAuth token-exchange proxy so no client_secret is shipped in the desktop binary.
var DefaultGoogleTokenProxyURL = "https://overtune-oauth-proxy.noob-ssooff-957.workers.dev/token"

// ResolveGoogleTokenProxyURL returns an optional HTTPS token-exchange proxy URL
// from OVERTUNE_GOOGLE_TOKEN_PROXY_URL or DefaultGoogleTokenProxyURL.
func ResolveGoogleTokenProxyURL() string {
	LoadDotEnv()
	raw := strings.TrimSpace(os.Getenv("OVERTUNE_GOOGLE_TOKEN_PROXY_URL"))
	if raw == "" {
		raw = strings.TrimSpace(DefaultGoogleTokenProxyURL)
	}
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	if u.Scheme == "https" || (u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")) {
		return strings.TrimRight(raw, "/")
	}
	return ""
}

// BuildGoogleAuthURL constructs the PKCE + OIDC authorization URL.
// Only minimal OIDC scopes (openid profile email) are requested.
func BuildGoogleAuthURL(clientID, redirectURI, state, nonce, codeChallenge string) string {
	v := url.Values{}
	v.Set("client_id", clientID)
	v.Set("redirect_uri", redirectURI)
	v.Set("response_type", "code")
	v.Set("scope", "openid profile email")
	v.Set("state", state)
	v.Set("nonce", nonce)
	v.Set("code_challenge", codeChallenge)
	v.Set("code_challenge_method", "S256")
	v.Set("access_type", "offline")
	v.Set("prompt", "select_account")
	return googleAuthEndpoint + "?" + v.Encode()
}

// OIDCTokenResponse models Google's OAuth2 token endpoint payload.
type OIDCTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
}

// IDTokenClaims represents verified Google OIDC ID token claims.
type IDTokenClaims struct {
	Issuer        string `json:"iss"`
	Subject       string `json:"sub"`
	Audience      string `json:"aud"`
	ExpiresAt     int64  `json:"exp"`
	IssuedAt      int64  `json:"iat"`
	Nonce         string `json:"nonce"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	Typ string `json:"typ"`
}

type jwksResponse struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// OIDCClient handles Google token exchange, refresh, revocation, and RS256 ID token verification.
type OIDCClient struct {
	HTTPClient     *http.Client
	TokenEndpoint  string
	RevokeEndpoint string
	JWKSEndpoint   string

	jwksMu      sync.Mutex
	cachedKeys  map[string]*rsa.PublicKey
	jwksExpires time.Time
}

// NewOIDCClient creates a production Google OIDC client.
func NewOIDCClient() *OIDCClient {
	return &OIDCClient{
		HTTPClient:     &http.Client{Timeout: 12 * time.Second},
		TokenEndpoint:  googleTokenEndpoint,
		RevokeEndpoint: googleRevokeEndpoint,
		JWKSEndpoint:   googleJWKSEndpoint,
		cachedKeys:     make(map[string]*rsa.PublicKey),
	}
}

func (c *OIDCClient) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *OIDCClient) resolveTokenEndpoint(secret string) string {
	if c != nil && c.TokenEndpoint != "" && c.TokenEndpoint != googleTokenEndpoint {
		return c.TokenEndpoint
	}
	if secret == "" {
		if proxy := ResolveGoogleTokenProxyURL(); proxy != "" {
			return proxy
		}
	}
	if c != nil && c.TokenEndpoint != "" {
		return c.TokenEndpoint
	}
	return googleTokenEndpoint
}

// ExchangeCode exchanges an authorization code + PKCE verifier for tokens.
func (c *OIDCClient) ExchangeCode(ctx context.Context, clientID, code, redirectURI, codeVerifier string) (OIDCTokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	secret := ResolveGoogleClientSecret()
	if secret != "" {
		form.Set("client_secret", secret)
	}
	form.Set("code", code)
	form.Set("code_verifier", codeVerifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", redirectURI)

	endpoint := c.resolveTokenEndpoint(secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return OIDCTokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Overtune/0.2.1")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return OIDCTokenResponse{}, fmt.Errorf("token exchange request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return OIDCTokenResponse{}, fmt.Errorf("token exchange rejected (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out OIDCTokenResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return OIDCTokenResponse{}, fmt.Errorf("decode token response: %w", err)
	}
	if strings.TrimSpace(out.IDToken) == "" {
		return OIDCTokenResponse{}, fmt.Errorf("token response missing id_token")
	}
	return out, nil
}

// RefreshToken refreshes an access/ID token using a saved refresh_token.
func (c *OIDCClient) RefreshToken(ctx context.Context, clientID, refreshToken string) (OIDCTokenResponse, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	secret := ResolveGoogleClientSecret()
	if secret != "" {
		form.Set("client_secret", secret)
	}
	form.Set("refresh_token", refreshToken)
	form.Set("grant_type", "refresh_token")

	endpoint := c.resolveTokenEndpoint(secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return OIDCTokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Overtune/0.2.1")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return OIDCTokenResponse{}, fmt.Errorf("token refresh failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return OIDCTokenResponse{}, fmt.Errorf("token refresh rejected (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out OIDCTokenResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return OIDCTokenResponse{}, fmt.Errorf("decode refresh response: %w", err)
	}
	return out, nil
}

// RevokeToken revokes a Google refresh or access token on logout.
func (c *OIDCClient) RevokeToken(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	form := url.Values{}
	form.Set("token", token)
	endpoint := c.RevokeEndpoint
	if endpoint == "" {
		endpoint = googleRevokeEndpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusBadRequest {
		return fmt.Errorf("revoke returned status %d", resp.StatusCode)
	}
	return nil
}

// VerifyIDToken validates JWT structure, RS256 signature against Google's JWKS,
// issuer, audience, expiry, nonce (when expectedNonce != ""), and subject.
func (c *OIDCClient) VerifyIDToken(ctx context.Context, rawJWT, expectedAudience, expectedNonce string, now time.Time) (IDTokenClaims, error) {
	parts := strings.Split(rawJWT, ".")
	if len(parts) != 3 {
		return IDTokenClaims{}, fmt.Errorf("%w: malformed JWT", ErrInvalidIDToken)
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: decode header: %v", ErrInvalidIDToken, err)
	}
	var hdr jwtHeader
	if err := json.Unmarshal(headerBytes, &hdr); err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: parse header: %v", ErrInvalidIDToken, err)
	}
	if hdr.Alg != "RS256" || strings.TrimSpace(hdr.Kid) == "" {
		return IDTokenClaims{}, fmt.Errorf("%w: unsupported alg %q or missing kid", ErrInvalidIDToken, hdr.Alg)
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: decode payload: %v", ErrInvalidIDToken, err)
	}
	var claims IDTokenClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: parse claims: %v", ErrInvalidIDToken, err)
	}

	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: decode signature: %v", ErrInvalidIDToken, err)
	}

	pubKey, err := c.getPublicKey(ctx, hdr.Kid, now)
	if err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: resolve JWKS key: %v", ErrInvalidIDToken, err)
	}

	signed := []byte(parts[0] + "." + parts[1])
	digest := sha256.Sum256(signed)
	if err := rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, digest[:], sigBytes); err != nil {
		return IDTokenClaims{}, fmt.Errorf("%w: signature verification failed", ErrInvalidIDToken)
	}

	if claims.Issuer != "https://accounts.google.com" && claims.Issuer != "accounts.google.com" {
		return IDTokenClaims{}, fmt.Errorf("%w: unexpected issuer %q", ErrInvalidIDToken, claims.Issuer)
	}
	if expectedAudience != "" && claims.Audience != expectedAudience {
		return IDTokenClaims{}, fmt.Errorf("%w: unexpected audience %q", ErrInvalidIDToken, claims.Audience)
	}
	if strings.TrimSpace(claims.Subject) == "" {
		return IDTokenClaims{}, fmt.Errorf("%w: missing subject", ErrInvalidIDToken)
	}
	if expectedNonce != "" && claims.Nonce != expectedNonce {
		return IDTokenClaims{}, fmt.Errorf("%w: nonce mismatch", ErrInvalidIDToken)
	}

	const clockSkewSec = 60
	nowUnix := now.Unix()
	if claims.ExpiresAt <= nowUnix-clockSkewSec {
		return IDTokenClaims{}, fmt.Errorf("%w: token expired", ErrInvalidIDToken)
	}
	if claims.IssuedAt > nowUnix+clockSkewSec {
		return IDTokenClaims{}, fmt.Errorf("%w: token issued in the future", ErrInvalidIDToken)
	}

	return claims, nil
}

func (c *OIDCClient) getPublicKey(ctx context.Context, kid string, now time.Time) (*rsa.PublicKey, error) {
	c.jwksMu.Lock()
	if key, ok := c.cachedKeys[kid]; ok && now.Before(c.jwksExpires) {
		c.jwksMu.Unlock()
		return key, nil
	}
	c.jwksMu.Unlock()

	endpoint := c.JWKSEndpoint
	if endpoint == "" {
		endpoint = googleJWKSEndpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("jwks fetch returned %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var jwks jwksResponse
	if err := json.Unmarshal(body, &jwks); err != nil {
		return nil, err
	}

	parsed := make(map[string]*rsa.PublicKey, len(jwks.Keys))
	for _, k := range jwks.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		if pub, err := parseRSAPublicKey(k.N, k.E); err == nil {
			parsed[k.Kid] = pub
		}
	}

	ttl := 5 * time.Minute
	if cc := resp.Header.Get("Cache-Control"); cc != "" {
		for _, part := range strings.Split(cc, ",") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "max-age=") {
				if sec, err := strconv.Atoi(strings.TrimPrefix(part, "max-age=")); err == nil && sec > 0 {
					ttl = time.Duration(sec) * time.Second
				}
			}
		}
	}

	c.jwksMu.Lock()
	c.cachedKeys = parsed
	c.jwksExpires = now.Add(ttl)
	c.jwksMu.Unlock()

	key, ok := parsed[kid]
	if !ok {
		return nil, fmt.Errorf("key %q not found in JWKS", kid)
	}
	return key, nil
}

func parseRSAPublicKey(nB64, eB64 string) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(nB64)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(eB64)
	if err != nil {
		return nil, err
	}
	n := new(big.Int).SetBytes(nb)
	e := 0
	for _, b := range eb {
		e = e<<8 + int(b)
	}
	if e <= 1 || n.Sign() <= 0 {
		return nil, fmt.Errorf("invalid RSA JWK parameters")
	}
	return &rsa.PublicKey{N: n, E: e}, nil
}
