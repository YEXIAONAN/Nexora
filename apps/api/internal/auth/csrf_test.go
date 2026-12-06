package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFBlocksMutationsWithoutHeader(t *testing.T) {
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "/api/v1/teams", nil))
		if recorder.Code != http.StatusForbidden {
			t.Errorf("%s without header: status = %d, want 403", method, recorder.Code)
		}
	}
}

func TestCSRFAllowsMutationsWithHeader(t *testing.T) {
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		request := httptest.NewRequest(method, "/api/v1/teams", nil)
		request.Header.Set(CSRFHeader, "1")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Errorf("%s with header: status = %d, want 200", method, recorder.Code)
		}
	}
}

func TestCSRFPassesSafeMethods(t *testing.T) {
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "/api/v1/meta", nil))
		if recorder.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", method, recorder.Code)
		}
	}
}

func TestCSRFRejectsWrongHeaderValue(t *testing.T) {
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(http.MethodPost, "/api/v1/teams", nil)
	request.Header.Set(CSRFHeader, "true")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", recorder.Code)
	}
}

func TestCSRFOriginChecks(t *testing.T) {
	// httptest.NewRequest sets Host to the target host, so "http://example.com"
	// is this origin and anything else is not.
	const host = "example.com"

	tests := []struct {
		name       string
		origin     string
		fetchSite  string
		wantStatus int
	}{
		{name: "no origin headers is a non-browser client", wantStatus: http.StatusOK},
		{name: "matching origin", origin: "http://example.com", wantStatus: http.StatusOK},
		{name: "port not present in Host does not match", origin: "http://example.com:80", wantStatus: http.StatusForbidden},
		{name: "matching https origin", origin: "https://example.com", wantStatus: http.StatusOK},
		{name: "foreign origin", origin: "https://evil.example", wantStatus: http.StatusForbidden},
		{name: "sibling subdomain", origin: "https://app.example.com", wantStatus: http.StatusForbidden},
		{name: "sandboxed null origin", origin: "null", wantStatus: http.StatusForbidden},
		{name: "opaque scheme", origin: "file://example.com", wantStatus: http.StatusForbidden},
		{name: "same-origin fetch metadata", fetchSite: "same-origin", wantStatus: http.StatusOK},
		{name: "user navigated fetch metadata", fetchSite: "none", wantStatus: http.StatusOK},
		{name: "cross-site fetch metadata", fetchSite: "cross-site", wantStatus: http.StatusForbidden},
		{name: "same-site fetch metadata", fetchSite: "same-site", wantStatus: http.StatusForbidden},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			request := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/v1/teams", nil)
			request.Header.Set(CSRFHeader, "1")
			if tc.origin != "" {
				request.Header.Set("Origin", tc.origin)
			}
			if tc.fetchSite != "" {
				request.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			if recorder.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tc.wantStatus)
			}
		})
	}
}

func TestCSRFAcceptsMatchingOriginWithPort(t *testing.T) {
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(http.MethodPost, "http://example.com:8080/api/v1/teams", nil)
	request.Header.Set(CSRFHeader, "1")
	request.Header.Set("Origin", "http://example.com:8080")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
}

func TestCSRFOriginCheckIsSkippedForSafeMethods(t *testing.T) {
	handler := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	request := httptest.NewRequest(http.MethodGet, "http://example.com/api/v1/meta", nil)
	request.Header.Set("Origin", "https://evil.example")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 for a safe method", recorder.Code)
	}
}
