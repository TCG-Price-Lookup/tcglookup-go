// Package tcglookup is the official Go SDK for the TCG Price Lookup API.
//
// Live trading card prices across Pokemon, Magic: The Gathering, Yu-Gi-Oh!,
// Disney Lorcana, One Piece TCG, Star Wars: Unlimited, and Flesh and Blood.
//
// Get a free API key at https://tcgpricelookup.com/tcg-api
//
// Quickstart:
//
//	import "github.com/TCG-Price-Lookup/tcglookup-go/tcglookup"
//
//	client := tcglookup.NewClient("tlk_live_...")
//	results, err := client.Cards.Search(ctx, &tcglookup.CardSearchParams{
//	    Q:    "charizard",
//	    Game: "pokemon",
//	    Limit: 5,
//	})
package tcglookup

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL   = "https://api.tcgpricelookup.com/v1"
	defaultUserAgent = "tcglookup-go/0.1.0"
	defaultTimeout   = 30 * time.Second
)

// Client is the entry point for all API operations.
//
// Construct via NewClient. The Cards, Sets, and Games fields expose
// the resource methods. RateLimit captures the most recent quota state.
type Client struct {
	apiKey    string
	baseURL   string
	userAgent string
	httpc     *http.Client

	Cards *CardsResource
	Sets  *SetsResource
	Games *GamesResource

	// RateLimit holds the most recent rate-limit headers from the API.
	// Reset after every successful request.
	RateLimit RateLimitInfo
}

// Option configures the Client at construction time.
type Option func(*Client)

// WithBaseURL overrides the default API base URL. Useful for testing
// or for self-hosted deployments.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient injects a custom *http.Client. Useful for adding
// custom transports, proxies, or instrumentation.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpc = h }
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// NewClient constructs a new Client with the given API key.
//
// Get a free API key at https://tcgpricelookup.com/tcg-api.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:    apiKey,
		baseURL:   defaultBaseURL,
		userAgent: defaultUserAgent,
		httpc:     &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.Cards = &CardsResource{client: c}
	c.Sets = &SetsResource{client: c}
	c.Games = &GamesResource{client: c}
	return c
}

// RateLimitInfo holds the most recent rate-limit window state.
type RateLimitInfo struct {
	Limit     int
	Remaining int
}

// Error represents a non-2xx response from the API. Inspect Status to
// branch on the HTTP code, or use errors.As against the typed wrappers.
type Error struct {
	Status  int
	URL     string
	Message string
	Body    []byte
}

func (e *Error) Error() string {
	return fmt.Sprintf("tcglookup: %s (HTTP %d)", e.Message, e.Status)
}

// AuthenticationError wraps a 401 response (missing or invalid API key).
type AuthenticationError struct{ *Error }

// PlanAccessError wraps a 403 response (your plan does not include this resource).
type PlanAccessError struct{ *Error }

// NotFoundError wraps a 404 response (card / set / game does not exist).
type NotFoundError struct{ *Error }

// RateLimitError wraps a 429 response (rate limit exceeded).
type RateLimitError struct{ *Error }

// request executes a GET request and decodes the JSON response into out.
// Errors are returned as the most specific typed wrapper available.
func (c *Client) request(ctx context.Context, path string, query url.Values, out any) error {
	full := c.baseURL + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, full, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	c.captureRateLimit(resp)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		return errorFromResponse(resp.StatusCode, full, body)
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("tcglookup: decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) captureRateLimit(resp *http.Response) {
	if v := resp.Header.Get("X-RateLimit-Limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.RateLimit.Limit = n
		}
	}
	if v := resp.Header.Get("X-RateLimit-Remaining"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.RateLimit.Remaining = n
		}
	}
}

func errorFromResponse(status int, urlStr string, body []byte) error {
	msg := extractMessage(body)
	if msg == "" {
		msg = fmt.Sprintf("HTTP %d", status)
	}
	base := &Error{Status: status, URL: urlStr, Message: msg, Body: body}
	switch status {
	case 401:
		return &AuthenticationError{base}
	case 403:
		return &PlanAccessError{base}
	case 404:
		return &NotFoundError{base}
	case 429:
		return &RateLimitError{base}
	default:
		return base
	}
}

func extractMessage(body []byte) string {
	var v struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &v)
	return v.Error
}

// addQuery is a small helper for resource methods that need to skip
// zero values when building query strings.
func addQuery(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func addQueryInt(q url.Values, key string, value int) {
	if value != 0 {
		q.Set(key, strconv.Itoa(value))
	}
}
