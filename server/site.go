package main

import (
	"bytes"
	"html"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"

	"github.com/swiftlylabs/minato/web"
)

const siteName = "SwiftlyS2"

var titles = map[string]string{
	"/features":    "Features - " + siteName,
	"/releases":    "Releases - " + siteName,
	"/rewind":      "2026 Rewind - " + siteName,
	"/rewind/2026": "2026 Rewind - " + siteName,
}

func pageTitle(p string) string {
	if t, ok := titles[p]; ok {
		return t
	}
	if strings.HasPrefix(p, "/releases/") {
		return titles["/releases"]
	}
	return siteName
}

func webApp(dev bool) http.Handler {
	if dev {
		h, err := web.Proxy("http://localhost:5173")
		if err != nil {
			log.Fatal(err)
		}
		return h
	}
	build, err := fs.Sub(dist, "dist/web")
	if err != nil {
		log.Fatal(err)
	}
	index, err := fs.ReadFile(build, "index.html")
	if err != nil || !bytes.Contains(index, []byte("<!--seo-->")) {
		log.Fatal("the web app is not built into server/dist/web: run `pnpm build` in web, then rebuild the server")
	}
	files := web.Static(build, web.Config{Immutable: "/assets/"})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isPage := (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
			path.Ext(r.URL.Path) == "" && !strings.HasPrefix(r.URL.Path, "/api/")
		if !isPage {
			files.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Content-Type-Options", "nosniff")
		tag := "<title>" + html.EscapeString(pageTitle(strings.TrimSuffix(r.URL.Path, "/"))) + "</title>"
		w.Write(bytes.Replace(index, []byte("<!--seo-->"), []byte(tag), 1))
	})
}
