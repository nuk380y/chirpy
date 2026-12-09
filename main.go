package main

import (
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	const filepathRoot = "."
	const port = "8080"

	apiCfg := &apiConfig{}

	mux := http.NewServeMux()
	// Chirpy application
	mux.Handle(
		"/app/",
		apiCfg.middlewareMetricsInc(
		  http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))),
		),
	)
	// Chirpy status page
	mux.HandleFunc("GET /api/healthz", handlerReady)
	// Check if a Chirp meets the basic criteria.
	mux.HandleFunc("POST /api/validate_chirp", validateJSON)
	// Metrics
	mux.HandleFunc("GET /admin/metrics", apiCfg.metrics)
	// Reset
	mux.HandleFunc("POST /admin/reset", apiCfg.reset)

	serv := &http.Server{
		Addr: ":" + port,
		Handler: mux,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(serv.ListenAndServe())
}
