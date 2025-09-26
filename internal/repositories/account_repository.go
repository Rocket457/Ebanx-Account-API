package repositories

import (
	"bank-api/internal/models"
	"errors"
	"sync"
)

// Define os métodos para persistência de contas
type AccountRepository interface {
	Reset()
	GetByID(id string) (*models.Account, error)
	Create(account *models.Account) error
	Update(account *models.Account) error
	Exists(id string) bool
}

// Implementa AccountRepository em memória
type MemoryAccountRepository struct {
	mu       sync.RWMutex
	accounts map[string]*models.Account
}

// Cria uma nova instância do repository em memória
func NewMemoryAccountRepository() AccountRepository {
	return &MemoryAccountRepository{
		accounts: make(map[string]*models.Account),
	}
}

// Limpa todas as contas
func (repo *MemoryAccountRepository) Reset() {
	repo.mu.Lock()
	defer repo.mu.Unlock()
	repo.accounts = make(map[string]*models.Account)
}

func (repo *MemoryAccountRepository) GetByID(id string) (*models.Account, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	account, exists := repo.accounts[id]
	if !exists {
		return nil, errors.New("account not found")
	}

	// Não estava nos requisitos, Retorna uma cópia da conta para evitar alteração direta no objeto e causar problema de concorrencia
	return &models.Account{
		ID:      account.ID,
		Balance: account.Balance,
	}, nil
}

func (repo *MemoryAccountRepository) Create(account *models.Account) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, exists := repo.accounts[account.ID]; exists {
		return errors.New("account already exists")
	}

	repo.accounts[account.ID] = &models.Account{
		ID:      account.ID,
		Balance: account.Balance,
	}

	return nil
}

// Update atualiza uma conta existente
func (repo *MemoryAccountRepository) Update(account *models.Account) error {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	if _, exists := repo.accounts[account.ID]; !exists {
		return errors.New("account not found")
	}

	repo.accounts[account.ID] = &models.Account{
		ID:      account.ID,
		Balance: account.Balance,
	}

	return nil
}

// Exists verifica se uma conta existe
func (repo *MemoryAccountRepository) Exists(id string) bool {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	_, exists := repo.accounts[id]
	return exists
}
