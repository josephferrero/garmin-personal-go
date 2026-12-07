package garmin

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var (
	// ErrEmptyAPIKey is returned when creating a client without an API key.
	ErrEmptyAPIKey = errors.New("garmin: personal API key must not be empty")
	// ErrUnauthorized indicates an invalid API key or rejected access token.
	ErrUnauthorized = errors.New("garmin: unauthorized")
	// ErrRateLimited indicates Garmin rejected a request due to rate limiting.
	ErrRateLimited = errors.New("garmin: rate limited")
	// ErrNotFound indicates the requested resource was not found.
	ErrNotFound = errors.New("garmin: not found")
)

// APIError represents a non-2xx or rate-limit response from the Garmin Personal API.
type APIError struct {
	StatusCode     int
	Endpoint       string
	Body           string
	RateLimitCount int
	RateLimitMax   int
}

func (e *APIError) Error() string {
	if e.RateLimitCount > 0 || e.RateLimitMax > 0 {
		return fmt.Sprintf("garmin: %s returned status %d (rate limit count=%d limit=%d)",
			e.Endpoint, e.StatusCode, e.RateLimitCount, e.RateLimitMax)
	}
	if e.Body != "" {
		return fmt.Sprintf("garmin: %s returned status %d: %s", e.Endpoint, e.StatusCode, e.Body)
	}
	return fmt.Sprintf("garmin: %s returned status %d", e.Endpoint, e.StatusCode)
}

// Unwrap allows errors.Is checks against ErrUnauthorized, ErrRateLimited, and ErrNotFound.
func (e *APIError) Unwrap() error {
	if e.RateLimitCount > 0 || e.RateLimitMax > 0 || e.StatusCode == http.StatusTooManyRequests {
		return ErrRateLimited
	}
	switch e.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrUnauthorized
	case http.StatusNotFound:
		return ErrNotFound
	default:
		return nil
	}
}

type rateLimitPayload struct {
	Count int   `json:"count"`
	Limit []any `json:"limit"`
}

func parseAPIError(status int, endpoint string, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: status,
		Endpoint:   endpoint,
		Body:       string(body),
	}
	if len(body) > 0 && body[0] == '{' {
		var rl struct {
			Count int `json:"count"`
			Limit int `json:"limit"`
		}
		if err := json.Unmarshal(body, &rl); err == nil && (rl.Count > 0 || rl.Limit > 0) {
			apiErr.RateLimitCount = rl.Count
			apiErr.RateLimitMax = rl.Limit
		} else {
			var rlArr rateLimitPayload
			if err := json.Unmarshal(body, &rlArr); err == nil && rlArr.Count > 0 {
				apiErr.RateLimitCount = rlArr.Count
			}
		}
	}
	return apiErr
}
