package handlers

import (
	"net/http"
	"strconv"
)

// Balance retorna o saldo de uma conta
func (handler *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	if accountID == "" {
		http.Error(w, "account_id is required", http.StatusBadRequest) // não está nos requisitos, mas levantei como boa prática
		return
	}

	balance, err := handler.AccountService.GetBalance(accountID)
	if err != nil {
		w.WriteHeader(http.StatusNotFound) // retorno do service implementando o requisito do 404 para conta não encontrada
		w.Write([]byte("0"))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(strconv.Itoa(balance)))
}
