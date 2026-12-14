package main

import (
	"github.com/nuk380y/chirpy/internal/database"
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"github.com/joho/godotenv"
)

import _ "github.com/lib/pq"

type apiConfig struct {
	fileserverHits atomic.Int32
	dbQueries *database.Queries
}

func main() {
	// Initialize connection to the database
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error connecting to database: %s", err)
	}

	const filepathRoot = "."
	const port = "8080"

	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		dbQueries: database.New(db),
	}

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
