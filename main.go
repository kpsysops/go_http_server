// main.go
package main

import (
	"fmt"
	"net/http"
	"os"
	"sync/atomic"

	"database/sql"

	"github.com/joho/godotenv"
	"github.com/kpsysops/go_http_server/internal/database"

	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
}

func main() {
	godotenv.Load(".env")
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf(err.Error())
	}
	dbQueries := database.New(db)

	cfg := apiConfig{}
	cfg.db = dbQueries
	baseHandler := http.FileServer(http.Dir("."))
	wrappedHandler := cfg.middlewareMetricInc(baseHandler)

	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", wrappedHandler))

	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", cfg.resetMetrics)
	mux.HandleFunc("POST /api/validate_chirp", cfg.validateChirp)

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(http.StatusText(http.StatusOK)))
	})

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	server.ListenAndServe()
}
