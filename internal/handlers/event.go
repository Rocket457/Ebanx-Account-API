package handlers

import (
	"bank-api/internal/models"
	"encoding/json"
	"net/http"
)

// Event processa eventos bancários (deposit, withdraw, transfer)
func (handler *Handler) Event(w http.ResponseWriter, r *http.Request) {
	var eventReq models.EventRequest
	if err := json.NewDecoder(r.Body).Decode(&eventReq); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest) // Retorna 400 caso o JSON seja inválido ou algum campo venha com tipo incorreto
		return
	}

	w.Header().Set("Content-Type", "application/json")

	switch eventReq.Type {
	case "deposit":
		handler.handleDeposit(w, eventReq)
	case "withdraw":
		handler.handleWithdraw(w, eventReq)
	case "transfer":
		handler.handleTransfer(w, eventReq)
	default:
		http.Error(w, "Invalid event type", http.StatusBadRequest)
	}
}

// handleDeposit processa depósitos
func (handler *Handler) handleDeposit(w http.ResponseWriter, eventReq models.EventRequest) {
	account, err := handler.AccountService.Deposit(eventReq.Destination, eventReq.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := models.EventResponse{
		Destination: account,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// handleWithdraw processa saques
func (handler *Handler) handleWithdraw(w http.ResponseWriter, eventReq models.EventRequest) {
	account, err := handler.AccountService.Withdraw(eventReq.Origin, eventReq.Amount)
	if err != nil {
		if err.Error() == "account not found" {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("0"))
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := models.EventResponse{
		Origin: account,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// handleTransfer processa transferências
func (handler *Handler) handleTransfer(w http.ResponseWriter, eventReq models.EventRequest) {
	originAccount, destinationAccount, err := handler.AccountService.Transfer(eventReq.Origin, eventReq.Destination, eventReq.Amount)
	if err != nil {
		if err.Error() == "origin account not found" {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("0"))
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := models.EventResponse{
		Origin:      originAccount,
		Destination: destinationAccount,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
