package webui

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:web
var source embed.FS

func Handler() http.Handler {
	webFiles, err := fs.Sub(source, "web")
	if err != nil {
		panic(err)
	}
	assets, err := fs.Sub(webFiles, "assets")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		file, err := fs.ReadFile(webFiles, "index.html")
		if err != nil {
			http.Error(w, "web interface unavailable", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(file)
	})
	return mux
}
