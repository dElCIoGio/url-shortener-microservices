package main

import (
	"net/http"
	"url-shortener-service/internal/config"
	"url-shortener-service/internal/handlers"
	"url-shortener-service/internal/storage"
)

func main() {
	//Get Configurations
	c, _ := config.GetConfig()

	//initialise the store
	store := storage.NewStore()

	// Initialise the handler
	handler := handlers.NewHandler(store, c)

	// Define Routes
	http.HandleFunc("/shorten", handler.ShortenURL) // POST /shorten
	http.HandleFunc("/", handler.RedirectURL)       // GET /:shortURL

	//start the server
	port := ":" + c.Port
	println("Server is running on port", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		println("Error starting server:", err)
	}

}
