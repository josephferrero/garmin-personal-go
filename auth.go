package garmin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	tokenExchangePath  = "/personalapitoken-service/personal-api/personal-api-key/token"
	defaultTokenTTL    = 23 * time.Hour
	tokenRefreshLeeway = 1 * time.Hour
)

// Token holds a short-lived OAuth2 Bearer JWT exchanged from a Personal API Key.
type Token struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// IsValid reports whether the token is non-empty and not expiring within leeway.
func (t Token) IsValid(leeway time.Duration) bool {
	if t.AccessToken == "" {
		return false
	}
	if t.ExpiresAt.IsZero() {
		return true
	}
	return time.Now().Add(leeway).Before(t.ExpiresAt)
}

// TokenStore persists exchanged Bearer tokens between requests and restarts.
type TokenStore interface {
	Load(ctx context.Context) (Token, error)
	Save(ctx context.Context, tok Token) error
	Clear(ctx context.Context) error
}

// MemoryTokenStore is a thread-safe in-memory TokenStore.
type MemoryTokenStore struct {
	mu  sync.RWMutex
	tok Token
}

// NewMemoryTokenStore creates an empty MemoryTokenStore.
func NewMemoryTokenStore() *MemoryTokenStore {
	return &MemoryTokenStore{}
}

func (s *MemoryTokenStore) Load(context.Context) (Token, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.tok, nil
}

func (s *MemoryTokenStore) Save(_ context.Context, tok Token) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tok = tok
	return nil
}

func (s *MemoryTokenStore) Clear(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tok = Token{}
	return nil
}

// FileTokenStore stores the cached Bearer token as a 0600 JSON file on disk.
type FileTokenStore struct {
	mu   sync.Mutex
	path string
}

// NewFileTokenStore creates a FileTokenStore backed by path.
func NewFileTokenStore(path string) *FileTokenStore {
	return &FileTokenStore{path: path}
}

func (s *FileTokenStore) Load(context.Context) (Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Token{}, nil
	}
	if err != nil {
		return Token{}, err
	}
	var tok Token
	if err := json.Unmarshal(data, &tok); err != nil {
		return Token{}, err
	}
	return tok, nil
}

func (s *FileTokenStore) Save(_ context.Context, tok Token) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *FileTokenStore) Clear(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := os.Remove(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ExchangeToken exchanges the configured Personal API Key for a 24h Bearer JWT
// and persists it in the client's TokenStore.
func (c *Client) ExchangeToken(ctx context.Context) (Token, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	return c.exchangeTokenLocked(ctx)
}

func (c *Client) ensureToken(ctx context.Context) (Token, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	tok, err := c.tokenStore.Load(ctx)
	if err == nil && tok.IsValid(tokenRefreshLeeway) {
		return tok, nil
	}
	return c.exchangeTokenLocked(ctx)
}

func (c *Client) refreshToken(ctx context.Context) (Token, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	_ = c.tokenStore.Clear(ctx)
	return c.exchangeTokenLocked(ctx)
}

func (c *Client) exchangeTokenLocked(ctx context.Context) (Token, error) {
	if err := c.waitTurn(ctx); err != nil {
		return Token{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+tokenExchangePath, nil)
	if err != nil {
		return Token{}, err
	}
	req.Header.Set("Authorization", "ApiKey "+c.apiKey)
	req.Header.Set("Accept", "text/plain, application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Token{}, fmt.Errorf("garmin: token exchange: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Token{}, fmt.Errorf("garmin: read token response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Token{}, parseAPIError(resp.StatusCode, tokenExchangePath, body)
	}

	raw := strings.TrimSpace(string(body))
	// Garmin returns a JSON payload on rate-limit conditions even with 200/429.
	if strings.HasPrefix(raw, "{") {
		apiErr := parseAPIError(http.StatusTooManyRequests, tokenExchangePath, []byte(raw))
		return Token{}, apiErr
	}
	if raw == "" {
		return Token{}, errors.New("garmin: token exchange returned empty token")
	}

	exp, ok := parseJWTExpiry(raw)
	if !ok {
		exp = time.Now().Add(defaultTokenTTL)
	}
	tok := Token{
		AccessToken: raw,
		ExpiresAt:   exp,
	}
	if err := c.tokenStore.Save(ctx, tok); err != nil {
		return Token{}, fmt.Errorf("garmin: save token: %w", err)
	}
	return tok, nil
}

func parseJWTExpiry(jwt string) (time.Time, bool) {
	parts := strings.Split(jwt, ".")
	if len(parts) < 2 {
		return time.Time{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, false
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp <= 0 {
		return time.Time{}, false
	}
	return time.Unix(claims.Exp, 0).UTC(), true
}
