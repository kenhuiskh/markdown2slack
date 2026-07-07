package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"markdown2slack/internal/converter"
)

type convertRequest struct {
	Markdown string `json:"markdown"`
}

type convertResponse struct {
	Slack       string `json:"slack"`
	HTMLPreview string `json:"htmlPreview"`
}

//go:embed static/*
var embeddedFiles embed.FS

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/convert", handleConvert)
	mux.Handle("/", http.FileServer(http.FS(mustStaticFS())))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("markdown2slack listening on http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func handleConvert(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req convertRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	slack := converter.Convert(req.Markdown)
	writeJSON(w, convertResponse{
		Slack:       slack,
		HTMLPreview: converter.HTMLPreview(slack),
	})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func mustStaticFS() fs.FS {
	staticFS, err := fs.Sub(embeddedFiles, "static")
	if err != nil {
		panic(fmt.Errorf("load static files: %w", err))
	}
	return staticFS
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
