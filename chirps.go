package main

import _ "github.com/lib/pq"

import (
	"github.com/google/uuid"
	"net/http"
	"fmt"
	"encoding/json"
	"github.com/herdinator-adrian/chirpy/internal/database"
	"github.com/herdinator-adrian/chirpy/internal/auth"
	//"database/sql"
	"time"
	"strings"
	"slices"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body string `json:"body"`
	UserID uuid.UUID `json:"user_id"`
}

func CreateChirp(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
		//UserID uuid.UUID `json:"user_id"`
	}
    decoder := json.NewDecoder(r.Body)
    params := parameters{}
    err := decoder.Decode(&params)
    if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error decoding parameters: %s", err))
		return
    }

	id, err := UserValidated(apiConfig, w, r)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Unauthorized: %v\n", err))
		return
	}

	err = validateChirp(params.Body)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Chirp not validated: %v", err))
		return
	}
	newBody := eliminateCurseWords(params.Body)

	dbChirp, err := apiConfig.queries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body: newBody, 
		UserID: id,
	})
	
	if err != nil{
		respondWithError(w, 500, fmt.Sprintf("Error creating chirp: %s", err))
		return
	}

	chirp := DbToChirp(dbChirp)

	respondWithJson(w, 201, chirp)
}

func GetChirps(userId uuid.UUID, sort string, apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	var dbChirps []database.Chirp
	var err error
	if userId == uuid.Nil {
		dbChirps, err = apiConfig.queries.GetChirps(r.Context())
	} else {
		dbChirps, err = apiConfig.queries.GetChirpsByUser(r.Context(), userId)
	}
	
	if err != nil{
		respondWithError(w, 500, fmt.Sprintf("Error getting chirps: %s", err))
		return
	}
	

	var chirps []Chirp
	for _, chirp := range dbChirps {
		chirps = append(chirps, DbToChirp(chirp))
	}

	if sort == "desc" {
		chirps = ReverseArray( chirps)
	}

	respondWithJson(w, 200, chirps)
}

func ReverseArray[T any](t []T) []T {
	var a []T
	for i := len(t) - 1; i >= 0; i-- {
		a = append(a, t[i])
	}
	return a
}

func GetChirp(id uuid.UUID, apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	dbChirp, err := apiConfig.queries.GetChirp(r.Context(), id)
	
	if err != nil{
		respondWithError(w, 404, fmt.Sprintf("Error getting chirp: %s", err))
		return
	}

	chirp := DbToChirp(dbChirp)

	respondWithJson(w, 200, chirp)
}

func DbToChirp(dbChirp database.Chirp) (Chirp) {
	chirp := Chirp{
		ID: dbChirp.ID,
		CreatedAt: dbChirp.CreatedAt,
		UpdatedAt: dbChirp.UpdatedAt,
		Body: dbChirp.Body,
		UserID: dbChirp.UserID,
	}
	return chirp
}

func DeleteChirp(id uuid.UUID, apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error getting bearer token: %v\n", err))
		return
	}

	userId, err := auth.ValidateJWT(token, apiConfig.secret)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error validating JWT: %v\n", err))
		return
	}

	chirp, err := apiConfig.queries.GetChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("Error getting chirp: %v\n", err))
		return
	}

	if chirp.UserID != userId {
		respondWithError(w, 403, fmt.Sprintf("Forbidden: no authorization."))
		return
	}

	err = apiConfig.queries.DeleteChirp(r.Context(), database.DeleteChirpParams{
		ID: id,
		UserID: userId,
	})
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("Error deleting chirp: %v\n", err))
		return
	}

	respondWithJson(w, 204, nil)
}

func validateChirp(body string) (err error) {
	if len(body) > 140 {
		return fmt.Errorf("Chirp too long.")
	}
	return nil
}


func eliminateCurseWords(msg string) string {
	if len(msg) == 0 {
		return ""
	}

	curse_words := []string{
		"kerfuffle",
		"sharbert",
		"fornax",
	}

	words := strings.Fields(msg)
	newBody := ""
	for i, word := range words {
		if slices.Contains(curse_words, strings.ToLower(word)) {
			newBody += "****"
		} else{
			newBody += word
		}
		if i < len(words) - 1 {
			newBody += " "
		}
	}
	return newBody
}