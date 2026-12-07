package garmin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Region selects the Garmin Connect Personal API server.
type Region string

const (
	// RegionGlobal targets the default global Personal API server.
	RegionGlobal Region = "https://personal.connectapi.garmin.com"
	// RegionChina targets the mainland China Personal API server.
	RegionChina Region = "https://personal.connectapi.garmin.cn"
)

const (
	defaultMinRequestInterval = 1 * time.Second
	defaultMaxRetries         = 3
	defaultHTTPTimeout        = 30 * time.Second
	defaultUserAgent          = "garmin-personal-go/0.1.0"
)

// Option configures a Client.
type Option func(*Client)

// WithRegion sets the Garmin API server region (RegionGlobal or RegionChina).
func WithRegion(r Region) Option {
	return func(c *Client) {
		if r != "" {
			c.baseURL = strings.TrimRight(string(r), "/")
		}
	}
}

// WithBaseURL overrides the API base URL (useful for testing or proxies).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if baseURL != "" {
			c.baseURL = strings.TrimRight(baseURL, "/")
		}
	}
}

// WithHTTPClient sets a custom *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithTokenStore sets a custom TokenStore for persisting exchanged 24h JWTs.
func WithTokenStore(store TokenStore) Option {
	return func(c *Client) {
		if store != nil {
			c.tokenStore = store
		}
	}
}

// WithMinRequestInterval sets the minimum delay between outgoing API requests.
// Pass 0 to disable client-side pacing.
func WithMinRequestInterval(d time.Duration) Option {
	return func(c *Client) {
		if d >= 0 {
			c.minInterval = d
		}
	}
}

// WithMaxRetries sets the maximum number of retry attempts on 429 or 5xx responses.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if n >= 0 {
			c.maxRetries = n
		}
	}
}

// WithUserAgent overrides the User-Agent header sent on requests.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		c.userAgent = ua
	}
}

// Client is a thread-safe client for the Garmin Connect Personal API v1.
type Client struct {
	apiKey      string
	baseURL     string
	httpClient  *http.Client
	tokenStore  TokenStore
	minInterval time.Duration
	maxRetries  int
	userAgent   string

	tokenMu sync.Mutex
	paceMu  sync.Mutex
	lastReq time.Time

	Activities   *ActivitiesService
	Health       *HealthService
	Wellness     *WellnessService
	WomensHealth *WomensHealthService
}

// NewClient creates a Garmin Personal API client authenticated with apiKey.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, ErrEmptyAPIKey
	}

	c := &Client{
		apiKey:      apiKey,
		baseURL:     string(RegionGlobal),
		httpClient:  &http.Client{Timeout: defaultHTTPTimeout},
		tokenStore:  NewMemoryTokenStore(),
		minInterval: defaultMinRequestInterval,
		maxRetries:  defaultMaxRetries,
		userAgent:   defaultUserAgent,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	c.Activities = &ActivitiesService{client: c}
	c.Health = &HealthService{client: c}
	c.Wellness = &WellnessService{client: c}
	c.WomensHealth = &WomensHealthService{client: c}
	return c, nil
}

func (c *Client) waitTurn(ctx context.Context) error {
	if c.minInterval <= 0 {
		return nil
	}
	c.paceMu.Lock()
	defer c.paceMu.Unlock()

	if !c.lastReq.IsZero() {
		wait := time.Until(c.lastReq.Add(c.minInterval))
		if wait > 0 {
			timer := time.NewTimer(wait)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	c.lastReq = time.Now()
	return nil
}

func (c *Client) doBytes(ctx context.Context, path string, query url.Values) ([]byte, error) {
	rc, err := c.doRaw(ctx, path, query)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	body, err := io.ReadAll(io.LimitReader(rc, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("garmin: read %s: %w", path, err)
	}
	return body, nil
}

func (c *Client) doRaw(ctx context.Context, path string, query url.Values) (io.ReadCloser, error) {
	tok, err := c.ensureToken(ctx)
	if err != nil {
		return nil, err
	}

	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	refreshed := false
	for attempt := 0; ; attempt++ {
		if err := c.waitTurn(ctx); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
		req.Header.Set("Accept", "application/json, application/zip, application/octet-stream, */*")
		if c.userAgent != "" {
			req.Header.Set("User-Agent", c.userAgent)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if attempt < c.maxRetries && ctx.Err() == nil {
				if sleepErr := sleepBackoff(ctx, attempt); sleepErr != nil {
					return nil, sleepErr
				}
				continue
			}
			return nil, fmt.Errorf("garmin: request %s: %w", path, err)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp.Body, nil
		}

		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized && !refreshed {
			refreshed = true
			tok, err = c.refreshToken(ctx)
			if err != nil {
				return nil, err
			}
			continue
		}

		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt < c.maxRetries {
			if sleepErr := sleepBackoff(ctx, attempt); sleepErr != nil {
				return nil, sleepErr
			}
			continue
		}

		return nil, parseAPIError(resp.StatusCode, path, errBody)
	}
}

func sleepBackoff(ctx context.Context, attempt int) error {
	base := 500 * time.Millisecond << attempt
	if base > 15*time.Second {
		base = 15 * time.Second
	}
	jitter := time.Duration(rand.Int64N(int64(base/2 + 1)))
	timer := time.NewTimer(base + jitter)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isEmptyJSON(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

func unmarshalObject[T any](data []byte, setRaw func(*T, json.RawMessage)) (T, error) {
	var v T
	if isEmptyJSON(data) {
		return v, nil
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return v, err
	}
	if setRaw != nil {
		setRaw(&v, json.RawMessage(data))
	}
	return v, nil
}

func unmarshalSlice[T any](data []byte, setRaw func(*T, json.RawMessage)) ([]T, error) {
	if isEmptyJSON(data) {
		return nil, nil
	}
	var rawItems []json.RawMessage
	if err := json.Unmarshal(data, &rawItems); err != nil {
		return nil, err
	}
	out := make([]T, len(rawItems))
	for i, raw := range rawItems {
		if err := json.Unmarshal(raw, &out[i]); err != nil {
			return nil, err
		}
		if setRaw != nil {
			setRaw(&out[i], raw)
		}
	}
	return out, nil
}
