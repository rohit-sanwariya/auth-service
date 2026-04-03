package router

import (
	"net/http"

	"auth-service/internal/handlers"
)

func SetupRouter() *http.Server {
	mux := http.NewServeMux()

	authHandler := handlers.NewAuthHandler()

	mux.HandleFunc("POST /register", authHandler.Register)

	return &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
}