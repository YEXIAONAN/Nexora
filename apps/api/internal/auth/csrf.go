package auth

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/YEXIAONAN/Nexora/apps/api/internal/httpx"
)

// CSRFHeader must be present on mutating API requests. A custom header cannot
// be set by cross-origin forms or simple requests, and no CORS policy allows
// foreign origins, so this plus SameSite=Lax cookies blocks CSRF (ADR 0006).
const CSRFHeader = "X-Nexora-CSRF"

// CSRF protects mutating methods. Safe methods pass through untouched.
//
// Three independent checks guard a mutation, so a single gap is not enough to
// forge one:
//
//  1. the cookie is SameSite=Lax and host-only, so it is not attached to
//     cross-site subrequests;
//  2. a custom header must be present, which a cross-origin form cannot set;
//  3. the browser-declared origin must match this host.
//
// Check 3 is the part that makes the header alone insufficient — a page on a
// sibling origin could otherwise be tricked into sending the header if any
// future CORS relaxation appeared.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if r.Header.Get(CSRFHeader) != "1" {
				httpx.WriteError(w, r, nil, httpx.Forbidden("mutating requests require the "+CSRFHeader+" header"))
				return
			}
			if !sameOriginRequest(r) {
				httpx.WriteError(w, r, nil, httpx.Forbidden("cross-origin mutating requests are not allowed"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// sameOriginRequest reports whether the request was issued by this origin.
//
// Absent headers are allowed on purpose: non-browser clients (CLI, tests,
// service automation) never send them, and they already had to set CSRFHeader.
// The checks here only constrain what a browser page can do.
func sameOriginRequest(r *http.Request) bool {
	// Sec-Fetch-Site cannot be set by page script and is sent by current
	// browsers. "none" means a user-initiated navigation, which is not a
	// cross-site subrequest.
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
	default:
		return false
	}

	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	// A sandboxed iframe sends the literal value "null", which parses to an
	// empty host and is rejected above.
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return strings.EqualFold(parsed.Host, r.Host)
}
