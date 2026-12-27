package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
)

func TestCacheControlFor(t *testing.T) {
	anon := httptest.NewRequest(http.MethodGet, "/", nil)

	withCookie := httptest.NewRequest(http.MethodGet, "/", nil)
	withCookie.AddCookie(&http.Cookie{Name: "userID", Value: "12345"})

	emptyCookie := httptest.NewRequest(http.MethodGet, "/", nil)
	emptyCookie.AddCookie(&http.Cookie{Name: "userID", Value: ""})

	post := httptest.NewRequest(http.MethodPost, "/vote", nil)

	tests := []struct {
		name       string
		request    *http.Request
		status     int
		setsCookie bool
		ttl        int
		want       string
	}{
		{"anonymous ranking page", anon, http.StatusOK, false, rankingPageCacheSeconds, "public, max-age=0, s-maxage=60"},
		{"anonymous stats page", anon, http.StatusOK, false, statsPageCacheSeconds, "public, max-age=0, s-maxage=300"},
		{"anonymous static page", anon, http.StatusOK, false, staticPageCacheSeconds, "public, max-age=0, s-maxage=86400"},
		{"logged-in visitor", withCookie, http.StatusOK, false, rankingPageCacheSeconds, "private, no-store"},
		{"empty userID cookie", emptyCookie, http.StatusOK, false, rankingPageCacheSeconds, "private, no-store"},
		{"server error", anon, http.StatusInternalServerError, false, rankingPageCacheSeconds, "private, no-store"},
		{"bad request", anon, http.StatusBadRequest, false, statsPageCacheSeconds, "private, no-store"},
		{"redirect", anon, http.StatusTemporaryRedirect, false, rankingPageCacheSeconds, "private, no-store"},
		{"sets cookie", anon, http.StatusOK, true, rankingPageCacheSeconds, "private, no-store"},
		{"post", post, http.StatusOK, false, rankingPageCacheSeconds, "private, no-store"},
		{"zero ttl route", anon, http.StatusOK, false, 0, "private, no-store"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cacheControlFor(tt.request, tt.status, tt.setsCookie, tt.ttl)
			if got != tt.want {
				t.Errorf("cacheControlFor = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWithCacheHeaders(t *testing.T) {
	ok := func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		_, _ = w.Write([]byte("ok"))
	}
	fail := func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}

	tests := []struct {
		name    string
		handler httprouter.Handle
		cookie  bool
		want    string
	}{
		{"anonymous ok is public", ok, false, "public, max-age=0, s-maxage=60"},
		{"logged-in ok is private", ok, true, "private, no-store"},
		{"anonymous error is private", fail, false, "private, no-store"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.cookie {
				req.AddCookie(&http.Cookie{Name: "userID", Value: "12345"})
			}
			rec := httptest.NewRecorder()
			withCacheHeaders(rankingPageCacheSeconds, tt.handler)(rec, req, nil)
			if got := rec.Header().Get("Cache-Control"); got != tt.want {
				t.Errorf("Cache-Control = %q, want %q", got, tt.want)
			}
			if got := rec.Header().Get("Vary"); got != "Cookie" {
				t.Errorf("Vary = %q, want %q", got, "Cookie")
			}
		})
	}
}
