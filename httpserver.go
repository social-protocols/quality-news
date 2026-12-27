//nolint:typecheck
package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"time"

	"github.com/julienschmidt/httprouter"
	"github.com/pkg/errors"
)

const (
	// writeTimeout      = 2500 * time.Millisecond
	writeTimeout      = 60 * time.Second
	readHeaderTimeout = 5 * time.Second
)

//go:embed static
var staticFS embed.FS

func (app app) httpServer(onPanic func(error)) *http.Server {
	l := app.logger

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	listenAddress := os.Getenv("LISTEN_ADDRESS")

	staticRoot, err := fs.Sub(staticFS, "static")
	if err != nil {
		LogFatal(l, "fs.Sub", err)
	}

	server := &http.Server{
		Addr:              listenAddress + ":" + port,
		WriteTimeout:      writeTimeout - 100*time.Millisecond,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	router := httprouter.New()
	router.GET("/static/*filepath", app.serveFiles(http.FS(staticRoot)))

	router.GET("/", withCacheHeaders(rankingPageCacheSeconds, middleware("hntop", l, onPanic, app.frontpageHandler("hntop"))))
	router.GET("/new", withCacheHeaders(rankingPageCacheSeconds, middleware("new", l, onPanic, app.frontpageHandler("new"))))
	router.GET("/top", withCacheHeaders(rankingPageCacheSeconds, middleware("top", l, onPanic, app.frontpageHandler("hntop"))))
	router.GET("/best", withCacheHeaders(rankingPageCacheSeconds, middleware("best", l, onPanic, app.frontpageHandler("best"))))
	router.GET("/ask", withCacheHeaders(rankingPageCacheSeconds, middleware("ask", l, onPanic, app.frontpageHandler("ask"))))
	router.GET("/show", withCacheHeaders(rankingPageCacheSeconds, middleware("show", l, onPanic, app.frontpageHandler("show"))))
	router.GET("/raw", withCacheHeaders(rankingPageCacheSeconds, middleware("raw", l, onPanic, app.frontpageHandler("raw"))))
	router.GET("/fair", withCacheHeaders(rankingPageCacheSeconds, middleware("fair", l, onPanic, app.frontpageHandler("fair"))))
	router.GET("/upvoterate", withCacheHeaders(rankingPageCacheSeconds, middleware("upvoterate", l, onPanic, app.frontpageHandler("upvoterate"))))
	router.GET("/best-upvoterate", withCacheHeaders(rankingPageCacheSeconds, middleware("best-upvoterate", l, onPanic, app.frontpageHandler("best-upvoterate"))))
	router.GET("/penalties", withCacheHeaders(rankingPageCacheSeconds, middleware("penalties", l, onPanic, app.frontpageHandler("penalties"))))
	router.GET("/boosts", withCacheHeaders(rankingPageCacheSeconds, middleware("boosts", l, onPanic, app.frontpageHandler("boosts"))))
	router.GET("/resubmissions", withCacheHeaders(rankingPageCacheSeconds, middleware("resubmissions", l, onPanic, app.frontpageHandler("resubmissions"))))
	router.GET("/stats", withCacheHeaders(statsPageCacheSeconds, middleware("stats", l, onPanic, app.statsHandler())))
	router.GET("/about", withCacheHeaders(staticPageCacheSeconds, middleware("about", l, onPanic, app.aboutHandler())))
	router.GET("/algorithms", withCacheHeaders(staticPageCacheSeconds, middleware("algorithms", l, onPanic, app.algorithmsHandler())))

	router.POST("/vote", withCacheHeaders(0, middleware("upvote", l, onPanic, app.voteHandler())))

	router.GET("/score", withCacheHeaders(0, middleware("score", l, onPanic, app.scoreHandler())))

	router.GET("/login", withCacheHeaders(0, middleware("login", l, onPanic, app.loginHandler())))
	router.GET("/logout", withCacheHeaders(0, middleware("logout", l, onPanic, app.logoutHandler())))

	router.GET("/health", withCacheHeaders(0, middleware("health", l, onPanic, app.healthHandler())))
	router.HEAD("/health", withCacheHeaders(0, middleware("health", l, onPanic, app.healthHandler())))
	router.GET("/crawl-health", withCacheHeaders(0, middleware("crawl-health", l, onPanic, app.crawlHealthHandler())))
	router.HEAD("/crawl-health", withCacheHeaders(0, middleware("crawl-health", l, onPanic, app.crawlHealthHandler())))

	server.Handler = app.preRouterMiddleware(router, writeTimeout-100*time.Millisecond)

	return server
}

func (app app) frontpageHandler(ranking string) func(http.ResponseWriter, *http.Request, OptionalFrontPageParams) error {
	return func(w http.ResponseWriter, r *http.Request, params OptionalFrontPageParams) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		err := app.serveFrontPage(r, w, ranking, params.WithDefaults())
		return errors.Wrap(err, "serveFrontPage")
	}
}

func (app app) statsHandler() func(http.ResponseWriter, *http.Request, StatsPageParams) error {
	return func(w http.ResponseWriter, r *http.Request, params StatsPageParams) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		userID := app.getUserID(r)
		return app.statsPage(w, r, params, userID)
	}
}

func (app app) serveFiles(root http.FileSystem) func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
	fileServer := http.FileServer(root)

	return func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		w.Header().Set("Cache-Control", "public, max-age=86400") // 1 hours
		r.URL.Path = p.ByName("filepath")
		fileServer.ServeHTTP(w, r)
	}
}
