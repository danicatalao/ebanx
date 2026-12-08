package main

import (
	"log"
	"net/http"
	"os"

	httpadapter "ebanx/api/internal/adapters/http"
	"ebanx/api/internal/adapters/memory"
	"ebanx/api/internal/application"
)

func main() {
	repo := memory.NewAccountRepository()
	service := application.NewAccountService(repo)
	handler := httpadapter.NewHandler(service)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
