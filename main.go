package main

import _ "github.com/lib/pq"

import (
	"net/http"
	"fmt"
	"github.com/google/uuid"
	//"encoding/json"
	"github.com/joho/godotenv"
	"os"
	"github.com/herdinator-adrian/chirpy/internal/database"
	"database/sql"
)

func main(){
	fmt.Printf("ok")

	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secret := os.Getenv("SECRET")
	polka_key := os.Getenv("POLKA_KEY")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("%v", err)
	}

	dbQueries := database.New(db)

	apiConfig := &apiConfig{queries: dbQueries, platform: platform, secret: secret, polkaKey: polka_key}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, apiConfig.getFileserverHits())))
	})

	mux.HandleFunc("GET /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		reset(apiConfig, w, r)
	})

	mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		reset(apiConfig, w, r)
	})

	mux.HandleFunc("POST /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		CreateChirp(apiConfig, w, r)
	})

	mux.HandleFunc("GET /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("author_id")
		targetId, err := uuid.Parse(id)
		if err != nil {
			targetId = uuid.Nil
		}
		sort := r.URL.Query().Get("sort")
		if sort == "" {
			sort = "asc"
		}
		GetChirps(targetId, sort, apiConfig, w, r)
	})

	mux.HandleFunc("GET /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("chirpID")
		targetId, err := uuid.Parse(idStr)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("Path not found: %v", err))
		}
		GetChirp(targetId, apiConfig, w, r)
	})

	mux.HandleFunc("DELETE /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("chirpID")
		targetId, err := uuid.Parse(idStr)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("Path not found: %v", err))
		}
		DeleteChirp(targetId, apiConfig, w, r)
	})

	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		CreateUser(apiConfig, w, r)
	})

	mux.HandleFunc("PUT /api/users", func(w http.ResponseWriter, r *http.Request) {
		UpdateUser(apiConfig, w, r)
	})

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		Login(apiConfig, w, r)
	})

	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		Refresh(apiConfig, w, r)
	})

	mux.HandleFunc("POST /api/revoke", func(w http.ResponseWriter, r *http.Request) {
		Revoke(apiConfig, w, r)
	})

	mux.HandleFunc("POST /api/polka/webhooks", func(w http.ResponseWriter, r *http.Request) {
		UpgradeToChirpyRed(apiConfig, w, r)
	})

	mux.Handle("/app/", apiConfig.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir("./app")))))
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	server.ListenAndServe()
}

func reset(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	apiConfig.resetFileserverHits()

	if apiConfig.platform != "dev" {
		respondWithError(w, 403, "Forbidden: can be accessed only in a local development environment.")
		return
	}

	apiConfig.queries.DeleteUsers(r.Context())
}