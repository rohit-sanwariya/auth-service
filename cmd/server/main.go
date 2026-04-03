package main

import (
	"log"

	"auth-service/internal/router"
)

func main() {
	r := router.SetupRouter()

	log.Println("server started on :8080")

	if err := r.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}