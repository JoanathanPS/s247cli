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
// (called once after a 401). The source may decline to refresh, for example
// when it already did in this process; it then returns the current token and
// the client does not retry.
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

	renewer Renewer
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
	// RetryAfter is the Retry-After header of a 429, as sent (seconds or a date).
	RetryAfter string `json:"retry_after,omitempty"`
	// Auth classifies a 401; AuthUnknown for every other error.
	Auth AuthKind `json:"-"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("site24x7 API error (HTTP %d, code %d): %s", e.HTTPStatus, e.Code, e.Message)
}

type envelope struct {
	Code int `json:"code"`
	// ErrorCode is how Site24x7 names the code in an error body, for example
	// {"error_code":1001,"message":"Resource not found."}. Success bodies use "code".
	ErrorCode int             `json:"error_code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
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
	tok, err := c.Token(ctx, false)
	if err != nil {
		return nil, err
	}
	refreshTried, skipped, rejected := false, false, ""
	for attempt := 0; ; attempt++ {
		status, body, hdr, err := c.do(ctx, u, tok, version)
		if err != nil {
			return nil, err
		}
		ra := RetryAfterOf(hdr)
		switch {
		case status == http.StatusUnauthorized && !refreshTried:
			// One refresh decision per request; the token source allows at most
			// one real refresh per process.
			refreshTried, rejected = true, tok
			next, retry, err := c.renewer.Handle401(ctx, c.Token, tok)
			if err != nil {
				return nil, err
			}
			if retry {
				tok = next
				attempt--
				continue
			}
			skipped = true
		case status == http.StatusTooManyRequests && ra == "" && attempt < retries:
			// No server hint: the short backoff below. With a Retry-After the
			// caller decides when to come back.
			sleep(time.Duration(1<<attempt) * 500 * time.Millisecond)
			continue
		case status >= 500 && attempt < retries && !isInvalidData(status, body):
			sleep(time.Duration(1<<attempt) * 500 * time.Millisecond)
			continue
		}
		var env envelope
		if err := json.Unmarshal(body, &env); err != nil {
			e := &Error{HTTPStatus: status, Code: -1, Message: "response is not JSON", RetryAfter: ra}
			if status == http.StatusUnauthorized {
				e.Auth = c.renewer.Classify(0, skipped, tok, rejected)
			}
			return nil, e
		}
		if env.Code == 0 {
			env.Code = env.ErrorCode
		}
		if status >= 300 || env.Code != 0 {
			msg := env.Message
			if msg == "" {
				msg = http.StatusText(status)
			}
			e := &Error{HTTPStatus: status, Code: env.Code, Message: msg, RetryAfter: ra}
			if status == http.StatusUnauthorized {
				e.Auth = c.renewer.Classify(env.Code, skipped, tok, rejected)
			}
			return nil, e
		}
		c.renewer.Success(tok)
		if c.Cache != nil && len(env.Data) > 0 {
			c.Cache.Put(key, env.Data)
		}
		return env.Data, nil
	}
}

// CodeInvalidData is the Site24x7 error code for "Invalid data provided for
// the resource". For a path that names one record by ID it comes back as HTTP
// 500 when that record does not exist.
const CodeInvalidData = 1000

// isInvalidData reports a 5xx body that is this deterministic answer, which a
// retry cannot change.
func isInvalidData(status int, body []byte) bool {
	if status < 500 {
		return false
	}
	var env envelope
	return json.Unmarshal(body, &env) == nil && env.ErrorCode == CodeInvalidData
}

func (c *Client) do(ctx context.Context, u, token, version string) (int, []byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, nil, nil, err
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
		return 0, nil, nil, fmt.Errorf("calling Site24x7: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	return resp.StatusCode, b, resp.Header, err
}
