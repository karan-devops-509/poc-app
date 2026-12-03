package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type infoResponse struct {
	App                string `json:"app"`
	Env                string `json:"env"`
	Version            string `json:"version"`
	SecretLoaded       bool   `json:"secret_loaded"`
	SecretSha256Prefix string `json:"secret_sha256_prefix,omitempty"`
	Message            string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	mux := http.NewServeMux()

	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
	mux.HandleFunc("GET /", healthHandler)
	mux.HandleFunc("GET /health", healthHandler)

	mux.HandleFunc("GET /info", func(w http.ResponseWriter, r *http.Request) {
		secret := os.Getenv("POC_API_SECRET")
		resp := infoResponse{
			App:          "poc-app",
			Env:          envOrDefault("APP_ENV", "unknown"),
			Version:      envOrDefault("APP_VERSION", "dev"),
			SecretLoaded: secret != "",
			Message:      "hello from hands-on lab 3!",
		}
		if secret != "" {
			sum := sha256.Sum256([]byte(secret))
			resp.SecretSha256Prefix = hex.EncodeToString(sum[:])[:8]
		}
		writeJSON(w, http.StatusOK, resp)
	})

	addr := ":8080"
	log.Printf("poc-app listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
