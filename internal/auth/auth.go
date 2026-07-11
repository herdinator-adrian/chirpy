package auth

import (
	"fmt"
	"strings"
	"github.com/google/uuid"
	"time"
	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"crypto/rand"
	"encoding/hex"
)

func HashPassword(password string) (string, error) {
	hashed_password, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}

	return hashed_password, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	is_password, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}

	return is_password, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	mySigningKey := []byte(tokenSecret)

	// Create the Claims
	claims := &jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject: userID.String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(mySigningKey)
	if err != nil {
		return "", err
	}

	return ss, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	} 
	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok {
		return uuid.Nil, fmt.Errorf("unknown claims type, cannot proceed")
	}

	id, err := uuid.Parse(claims.Subject)

	return id, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	bearerToken := headers.Get("authorization")

	if !strings.HasPrefix(bearerToken, "Bearer ") {
		return "", fmt.Errorf("Authorization header should have 'Bearer ' prefix!")
	}

	token := strings.Fields(bearerToken)[1]

	fmt.Printf("Token obtained: %s\n", token)

	return token, nil
}

func GetAPIKey(headers http.Header) (string, error) {
	apiKey := headers.Get("Authorization")

	if !strings.HasPrefix(apiKey, "ApiKey ") {
		return "", fmt.Errorf("Authorization header should have 'ApiKey ' prefix!")
	}

	key := strings.Fields(apiKey)[1]

	fmt.Printf("ApiKey obtained: %s\n", key)

	return key, nil
}

func MakeRefreshToken() string {
	key := make([]byte, 32)
	rand.Read(key)

	token := hex.EncodeToString(key)
	return token
}