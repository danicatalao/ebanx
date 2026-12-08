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
	store := memory.NewAccountStore()
	service := application.NewAccountService(store)
	handler := httpadapter.NewHandler(service)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler.Routes()))
}
