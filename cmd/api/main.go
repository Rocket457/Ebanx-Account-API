package main

import (
	"log"
	"net/http"

	"bank-api/internal/handlers"
	"bank-api/internal/repositories"
	"bank-api/internal/services"

	"github.com/gorilla/mux"
)

func main() {
	accountRepo := repositories.NewMemoryAccountRepository()
	accountService := services.NewAccountService(accountRepo)
	handler := &handlers.Handler{AccountService: accountService}

	router := mux.NewRouter()
	router.HandleFunc("/reset", handler.Reset).Methods("POST")
	router.HandleFunc("/balance", handler.Balance).Methods("GET")
	router.HandleFunc("/event", handler.Event).Methods("POST")

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
