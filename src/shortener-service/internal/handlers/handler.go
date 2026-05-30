package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"url-shortener-service/internal/config"
	"url-shortener-service/internal/models"
	"url-shortener-service/internal/storage"
)

type Handler struct {
	store  storage.Store
	config config.Config
}

type CreateShortUrlRequest struct {
	URL string `json:"url"`
}

func NewHandler(store storage.Store, config config.Config) *Handler {
	return &Handler{store: store, config: config}
}

func (h *Handler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateShortUrlRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "Missing `url` field", http.StatusBadRequest)
		return
	}

	shortURL := models.GenerateShortURL()

	if err := h.store.Save(shortURL, req.URL); err != nil {
		http.Error(w, "Failed to save URL", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func (h *Handler) RedirectURL(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	shortURL := r.URL.Path[1:]
	fmt.Println("shortURL:", shortURL)

	longURL, ok := h.store.Get(shortURL)
	if !ok {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(longURL))
}
