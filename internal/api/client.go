// Package api is a small client for the Site24x7 REST API.
// Docs: https://www.site24x7.com/help/api/
package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TokenFunc returns a valid access token; force=true asks for a refresh
// (called once after a 401).
type TokenFunc func(ctx context.Context, force bool) (string, error)

// Client calls one Site24x7 data center.
type Client struct {
	BaseURL   string // e.g. https://www.site24x7.in/api
	HTTP      *http.Client
	Token     TokenFunc
	UserAgent string
	Retries   int // retries on 429/5xx; default 2
	Sleep     func(time.Duration)
	// Cache, when set, serves repeated GETs from disk for a short time.
	// CacheScope (profile and data center) is part of every key. Only
	// successful Site24x7 responses are stored; OAuth traffic never passes here.
	Cache      ResponseCache
	CacheScope string
}

// ResponseCache stores the data of successful GET responses.
type ResponseCache interface {
	Get(key string) (json.RawMessage, bool)
	Put(key string, data json.RawMessage)
}

// cacheKey is a digest of everything that selects a response, never the token.
func (c *Client) cacheKey(u, version string) string {
	sum := sha256.Sum256([]byte(c.CacheScope + "|" + version + "|" + u))
	return hex.EncodeToString(sum[:])
}

// Error is a Site24x7 API error.
type Error struct {
	HTTPStatus int    `json:"http_status"`
	Code       int    `json:"code"`
	Message    string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("site24x7 API error (HTTP %d, code %d): %s", e.HTTPStatus, e.Code, e.Message)
}

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// DefaultVersion is the Site24x7 API version sent in the Accept header.
const DefaultVersion = "2.0"

// Get calls GET {BaseURL}{path}?query with API version 2.0 and returns the
// envelope's data.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (json.RawMessage, error) {
	return c.GetVersion(ctx, path, query, DefaultVersion)
}

// GetVersion is Get with an explicit API version. Some endpoints, such as
// Retrieve Monitor and Monitor Groups, document version 2.1.
func (c *Client) GetVersion(ctx context.Context, path string, query url.Values, version string) (json.RawMessage, error) {
	u := strings.TrimRight(c.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	key := ""
	if c.Cache != nil {
		key = c.cacheKey(u, version)
		if data, ok := c.Cache.Get(key); ok {
			return data, nil
		}
	}
	retries := c.Retries
	if retries == 0 {
		retries = 2
	}
	sleep := c.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	forced := false
	for attempt := 0; ; attempt++ {
		tok, err := c.Token(ctx, forced)
		if err != nil {
			return nil, err
		}
		status, body, err := c.do(ctx, u, tok, version)
		if err != nil {
			return nil, err
		}
		switch {
		case status == http.StatusUnauthorized && !forced:
			forced = true
			continue
		case (status == http.StatusTooManyRequests || status >= 500) && attempt < retries:
			sleep(time.Duration(1<<attempt) * 500 * time.Millisecond)
			continue
		}
		var env envelope
		if err := json.Unmarshal(body, &env); err != nil {
			return nil, &Error{HTTPStatus: status, Code: -1, Message: "response is not JSON"}
		}
		if status >= 300 || env.Code != 0 {
			msg := env.Message
			if msg == "" {
				msg = http.StatusText(status)
			}
			return nil, &Error{HTTPStatus: status, Code: env.Code, Message: msg}
		}
		if c.Cache != nil && len(env.Data) > 0 {
			c.Cache.Put(key, env.Data)
		}
		return env.Data, nil
	}
}

func (c *Client) do(ctx context.Context, u, token, version string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Zoho-oauthtoken "+token)
	req.Header.Set("Accept", "application/json; version="+version)
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("calling Site24x7: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	return resp.StatusCode, b, err
}
