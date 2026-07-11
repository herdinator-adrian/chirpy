package main

import (
	"net/http"
	"sync/atomic"
	"github.com/herdinator-adrian/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	queries *database.Queries
	platform string
	secret string
	polkaKey string
}

func (c *apiConfig) middlewareMetricsInc (next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (c *apiConfig) getFileserverHits() int32 {
	return c.fileserverHits.Load()
}

func (c *apiConfig) resetFileserverHits() {
	c.fileserverHits.Store(0)
}