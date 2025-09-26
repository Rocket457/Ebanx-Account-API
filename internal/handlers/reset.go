package handlers

import "net/http"

// Reset limpa o estado da aplicação
func (handler *Handler) Reset(w http.ResponseWriter, r *http.Request) {
	handler.AccountService.Reset()
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
