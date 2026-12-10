package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
)

// AuthKind says what a final HTTP 401 most likely means.
type AuthKind int

const (
	// AuthUnknown is the zero value: the error is not a classified 401.
	AuthUnknown AuthKind = iota
	// AuthInvalid: the token itself is bad. The login is no longer valid.
	AuthInvalid
	// AuthDenied: the token works (or is fresh), so the 401 is about this
	// resource: wrong account, wrong data center or a missing scope.
	AuthDenied
)

// CodeNotAuthorized is Site24x7 error 1100, "You are not authorized to
// perform this operation." It names a resource, not an expired token.
const CodeNotAuthorized = 1100

// tracker remembers which tokens have had a successful request in this
// process. It holds a digest, never the token.
type tracker struct {
	mu  sync.Mutex
	ok  map[string]bool
	bad map[string]bool // tokens that ended a request in an AuthInvalid 401
}

func digest(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:8])
}

func (t *tracker) succeeded(tok string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.ok == nil {
		t.ok = map[string]bool{}
	}
	t.ok[digest(tok)] = true
}

func (t *tracker) markBad(tok string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.bad == nil {
		t.bad = map[string]bool{}
	}
	t.bad[digest(tok)] = true
}

func (t *tracker) isBad(tok string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.bad[digest(tok)]
}

func (t *tracker) worked(tok string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.ok[digest(tok)]
}

// Renewer is the 401 policy shared by the read and write clients. A client
// embeds one and calls Handle401 at most once per request.
//
// The token source decides whether a refresh is allowed (once per process,
// never for a token under a minute old). When it hands back the token that was
// just rejected, nothing was refreshed and the request must fail at once.
type Renewer struct{ t tracker }

// Success records that tok was accepted.
func (r *Renewer) Success(tok string) { r.t.succeeded(tok) }

// Handle401 asks for a forced refresh after tok was rejected. It returns the
// token to retry with, or retry=false when the request must fail now.
func (r *Renewer) Handle401(ctx context.Context, token TokenFunc, tok string) (next string, retry bool, err error) {
	next, err = token(ctx, true)
	if err != nil {
		return "", false, err
	}
	return next, next != tok, nil
}

// Classify decides the AuthKind of a 401 that ended a request. toks are the
// tokens the request used (the rejected one and any refreshed one);
// refreshSkipped is true when no refresh happened because the token was fresh
// or already refreshed in this process. A token that worked before, a skipped
// refresh and Site24x7's "not authorized" code all point at the resource.
func (r *Renewer) Classify(errorCode int, refreshSkipped bool, toks ...string) AuthKind {
	for _, t := range toks {
		if t != "" && r.t.worked(t) {
			return AuthDenied
		}
	}
	// A token already found invalid stays invalid for later 401s, whose own
	// refresh is skipped because one was made.
	if len(toks) > 0 && toks[0] != "" && r.t.isBad(toks[0]) {
		return AuthInvalid
	}
	if refreshSkipped || errorCode == CodeNotAuthorized {
		return AuthDenied
	}
	if len(toks) > 0 && toks[0] != "" {
		r.t.markBad(toks[0])
	}
	return AuthInvalid
}

// RetryAfterOf returns the Retry-After header as given: seconds or an HTTP date.
func RetryAfterOf(h http.Header) string { return strings.TrimSpace(h.Get("Retry-After")) }
