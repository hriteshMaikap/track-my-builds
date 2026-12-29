// Package server answers the browser: data under /api/, screens for the rest.
package server

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"trackmybuilds/internal/store"
)

// health is what GET /api/health returns.
type health struct {
	Status    string `json:"status"`
	GoVersion string `json:"goVersion"`
}

// New connects each address to the function that answers it.
// webDir is the folder with the built screens.
func New(webDir string, data *store.Store) http.Handler {
	a := api{store: data}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/projects", a.listProjects)
	mux.HandleFunc("POST /api/projects", a.addProject)
	mux.HandleFunc("PUT /api/projects/{key}", a.editProject)
	mux.HandleFunc("POST /api/projects/{key}/archive", a.setArchived(true))
	mux.HandleFunc("POST /api/projects/{key}/restore", a.setArchived(false))
	mux.HandleFunc("/api/", handleUnknownAPI)
	mux.Handle("/", screens(webDir))
	return onlyFromHere(mux)
}

// onlyFromHere stops other websites, open in the same browser, from reading or
// changing the data behind the user's back.
func onlyFromHere(next http.Handler) http.Handler {
	next = http.NewCrossOriginProtection().Handler(next) // refuses changes sent by other sites
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host // there was no port
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "Open track-my-builds at 127.0.0.1.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, health{Status: "ok", GoVersion: runtime.Version()})
}

func handleUnknownAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "there is nothing at " + r.URL.Path})
}

// screens serves the built React files, or explains how to build them.
func screens(webDir string) http.Handler {
	files := http.FileServer(http.Dir(webDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
			http.Error(w, "The screens are not built yet. Run: npm --prefix web run build", http.StatusServiceUnavailable)
			return
		}
		files.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("could not send the reply:", err)
	}
}
