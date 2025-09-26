package handlers

import "bank-api/internal/services"

// Handler contém as dependências para os handlers
type Handler struct {
	AccountService services.AccountService
}
