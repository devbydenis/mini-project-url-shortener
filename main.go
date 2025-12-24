package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
)

// Model data pake Struct
type ShortenRequest struct {
	LongURL string `json:"url"`
}

// Storage sementara
var urlStore = make(map[string]string)

// Helper buat generate unique code
func generateShortCode() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = charset[rand.IntN(len(charset))]
	}
	return string(b)
}

func ShortenURLHandler(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.LongURL == "" {
		http.Error(w, "Input nggak valid, Bro", http.StatusBadRequest)
		return
	}

	code := generateShortCode()
	urlStore[code] = req.LongURL

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"short_url": fmt.Sprintf("http://localhost:8080/%s", code),
		"long_url":  req.LongURL,
	})
}

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
		// Ambil parameter {code} langsung dari mux!
		code := r.PathValue("code")
		
		longURL, ok := urlStore[code]
		if !ok {
			http.Error(w, "link-nya ngga valid bro!", http.StatusNotFound)
			return
		}

		http.Redirect(w, r, longURL, http.StatusTemporaryRedirect)
	}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /shorten", ShortenURLHandler)
	mux.HandleFunc("GET /{code}", RedirectHandler)

	PORT := 8080
	fmt.Printf("Server jalan di :%d!", PORT)
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Printf("Yah ada masalah nih, error: %v\n", err)
	}
}
