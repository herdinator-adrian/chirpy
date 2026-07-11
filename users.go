package main

import (
	"github.com/google/uuid"
	"net/http"
	"fmt"
	"encoding/json"
	"github.com/herdinator-adrian/chirpy/internal/auth"
	"github.com/herdinator-adrian/chirpy/internal/database"
	//"database/sql"
	"time"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	IsChirpyRed bool `json:"is_chirpy_red"`
	//Password string `json:"password"`
}

func CreateUser(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil{
		respondWithError(w, 500, fmt.Sprintf("Error decoding parameters: %s", err))
		return
	}

	hashed_password, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error hashing password: %s", err))
		return
	}

	dbUser, err := apiConfig.queries.CreateUser(r.Context(), database.CreateUserParams{
		Email: params.Email, 
		HashedPassword: hashed_password,
	})
	if err != nil{
		respondWithError(w, 500, fmt.Sprintf("Error creating user: %s", err))
		return
	}

	// We don't return the password
	user := User{
		ID: dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email: dbUser.Email,
		IsChirpyRed: dbUser.IsChirpyRed,
	}

	respondWithJson(w, 201, user)
}

func Login(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil{
		respondWithError(w, 500, fmt.Sprintf("Error decoding parameters: %s", err))
		return
	}

	dbUser, err := apiConfig.queries.GetUserByEmail(r.Context(), params.Email)
	if err != nil{
		respondWithError(w, 401, "Unauthorized: incorrect email or password")
		return
	}

	correct_password, err := auth.CheckPasswordHash(params.Password, dbUser.HashedPassword)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error checking password: %s", err))
		return
	}
	if !correct_password{
		respondWithError(w, 401, "Unauthorized: incorrect email or password")
		return
	}

	refresh_token, err := CreateRefreshToken(apiConfig, dbUser.ID, time.Duration(60 * 24) * time.Hour , w, r)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error while creating refresh token: %v\n", err))
		return
	}

	token, err := auth.MakeJWT(dbUser.ID, apiConfig.secret, time.Duration(3600) * time.Second)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error while making JWT: %v\n", err))
		return
	}

	// We don't return the password
	user := User{
		ID: dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email: dbUser.Email,
		Token: token,
		RefreshToken: refresh_token,
		IsChirpyRed: dbUser.IsChirpyRed,
	}

	respondWithJson(w, 200, user)
}

func UserValidated(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) (id uuid.UUID, err error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error while getting bearer token: %v\n", err)
	}

	id, err = auth.ValidateJWT(token, apiConfig.secret)
	if err != nil {
		return uuid.Nil, fmt.Errorf("Error validating JWT: %v\n", err)
	}

	/*if userID != id {
		fmt.Printf("Not validated.")
		return false, nil
	}*/

	return id, nil
}

func Refresh(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	type Token struct {
		Token string `json:"token"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error getting bearer token: %v\n", err))
		return
	}
	dbUser, err := apiConfig.queries.GetUserFromRefreshToken(r.Context(), token)
	if err != nil{
		respondWithError(w, 401, fmt.Sprintf("Error getting user with token in database: %v", err))
		return
	}
	newToken, err := auth.MakeJWT(dbUser.ID, apiConfig.secret, time.Duration(3600) * time.Second)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error while making JWT: %v\n", err))
		return
	}

	t := Token{
		Token: newToken,
	}

	respondWithJson(w, 200, t)
}

func Revoke(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error getting bearer token: %v\n", err))
		return
	}
	apiConfig.queries.RevokeToken(r.Context(), token)
	
	respondWithJson(w, 204, nil)
}

func CreateRefreshToken(apiConfig *apiConfig, id uuid.UUID, expiresIn time.Duration, w http.ResponseWriter, r *http.Request) (string, error) {
	token := auth.MakeRefreshToken()

	_, err := apiConfig.queries.CreateToken(r.Context(), database.CreateTokenParams{
		Token: token,
		UserID: id,
		ExpiresAt: time.Now().Add(expiresIn),
	})
	if err != nil{
		return "", fmt.Errorf("Errow while creating refresh token: %v", err)
	}
	return token, nil
}

func UpdateUser(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error getting bearer token: %v\n", err))
		return
	}

	id, err := auth.ValidateJWT(token, apiConfig.secret)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error getting validating JWT: %v\n", err))
		return
	}

	type parameters struct {
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil{
		respondWithError(w, 401, fmt.Sprintf("Error decoding parameters: %s", err))
		return
	}

	hashed_password, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error hashing password: %s", err))
		return
	}

	apiConfig.queries.UpdateUserValues(r.Context(), database.UpdateUserValuesParams{
		ID: id,
		Email: params.Email,
		HashedPassword: hashed_password,
	})

	dbUser, err := apiConfig.queries.GetUserByID(r.Context(), id)
	if err != nil {
		respondWithError(w, 401, fmt.Sprintf("Error getting user: %s", err))
		return
	}

	// We don't return the password
	user := User{
		ID: dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email: dbUser.Email,
		Token: token,
		IsChirpyRed: dbUser.IsChirpyRed,
	}

	respondWithJson(w, 200, user)
}

func UpgradeToChirpyRed(apiConfig *apiConfig, w http.ResponseWriter, r *http.Request) {
	isAuthorized, err := AuthorizePolka(apiConfig, r)
	if err != nil || !isAuthorized{
		respondWithError(w, 401, fmt.Sprintf("Forbidden"))
		return
	}

	type data struct {
		UserID uuid.UUID `json:"user_id"`
	}
	type parameters struct {
		Event string `json:"event"`
		Data data `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil{
		respondWithError(w, 404, fmt.Sprintf("Error decoding parameters: %s", err))
		return
	}

	if params.Event != "user.upgraded" {
		respondWithJson(w, 204, nil)
	}

	err = apiConfig.queries.UpgradeToChirpyRed(r.Context(), params.Data.UserID)
	if err != nil{
		respondWithError(w, 404, fmt.Sprintf("Error upgrading user to chirpy red: %s", err))
		return
	}

	respondWithJson(w, 204, nil)
}

func AuthorizePolka(apiConfig *apiConfig, r *http.Request) (bool, error) { 
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		return false, fmt.Errorf("Error while getting apiKey: %w\n", err)
	}
	return apiConfig.polkaKey == apiKey, nil
}