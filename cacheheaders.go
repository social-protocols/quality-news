package main

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

// Shared-cache TTLs for anonymous HTML pages. The front page data
// only changes on the once-a-minute crawl cycle, so a 60s shared
// cache is product-invisible while collapsing origin requests to
// roughly one per URL per Cloudflare colo per TTL window.
// max-age=0 keeps browsers revalidating; only shared caches
// (Cloudflare) may reuse the response, for s-maxage seconds.
const (
	rankingPageCacheSeconds = 60
	statsPageCacheSeconds   = 300
	staticPageCacheSeconds  = 86400 // /about, /algorithms
)

// cacheControlFor returns the Cache-Control value for a response.
//
// A response is shared-cacheable only if it is a successful GET
// page with a positive TTL, the request carried no userID cookie,
// and the response sets no cookie. Pages embed the visitor's
// userID and vote positions when the cookie is present, so any
// userID cookie at all (even an invalid/empty one, which the
// handlers still treat as a user) makes the response private.
// Errors, redirects, non-GET requests, and TTL 0 routes are
// private, no-store so they are never stored by a shared cache.
func cacheControlFor(r *http.Request, status int, setsCookie bool, ttlSeconds int) string {
	if ttlSeconds <= 0 || r.Method != http.MethodGet || status != http.StatusOK || setsCookie {
		return "private, no-store"
	}
	if _, err := r.Cookie("userID"); err == nil {
		return "private, no-store"
	}
	return fmt.Sprintf("public, max-age=0, s-maxage=%d", ttlSeconds)
}

// cacheHeaderWriter delays the Cache-Control decision until the
// status code is known, so error responses produced by the inner
// handler's error handling never carry a public header.
type cacheHeaderWriter struct {
	http.ResponseWriter
	request    *http.Request
	ttlSeconds int
	wroteHead  bool
}

func (w *cacheHeaderWriter) WriteHeader(status int) {
	if w.wroteHead {
		return
	}
	w.wroteHead = true
	setsCookie := len(w.ResponseWriter.Header().Values("Set-Cookie")) > 0
	w.ResponseWriter.Header().Set("Cache-Control", cacheControlFor(w.request, status, setsCookie, w.ttlSeconds))
	// The response varies on the userID cookie: anonymous copies
	// must not be served to logged-in visitors. Cloudflare needs
	// a matching Cache Rule bypass for the cookie; Vary covers
	// other shared caches.
	w.ResponseWriter.Header().Add("Vary", "Cookie")
	w.ResponseWriter.WriteHeader(status)
}

func (w *cacheHeaderWriter) Write(b []byte) (int, error) {
	if !w.wroteHead {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// withCacheHeaders wraps a route handler so its responses carry
// the Cache-Control policy for the given shared-cache TTL.
// ttlSeconds <= 0 means private, no-store.
func withCacheHeaders(ttlSeconds int, h httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		h(&cacheHeaderWriter{ResponseWriter: w, request: r, ttlSeconds: ttlSeconds}, r, ps)
	}
}
