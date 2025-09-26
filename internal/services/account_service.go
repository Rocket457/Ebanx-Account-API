package services

import (
	"bank-api/internal/models"
	"bank-api/internal/repositories"
	"errors"
)

// Define os métodos de negócio para contas
type AccountService interface {
	Reset()
	GetBalance(accountID string) (int, error)
	Deposit(accountID string, amount int) (*models.Account, error)
	Withdraw(accountID string, amount int) (*models.Account, error)
	Transfer(fromAccountID, toAccountID string, amount int) (*models.Account, *models.Account, error)
}

// Implementa AccountService
type accountService struct {
	accountRepo repositories.AccountRepository
}

// Cria uma nova instância do service
func NewAccountService(accountRepo repositories.AccountRepository) AccountService {
	return &accountService{
		accountRepo: accountRepo,
	}
}

func (s *accountService) Reset() {
	s.accountRepo.Reset()
}

func (s *accountService) GetBalance(accountID string) (int, error) {
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return 0, err
	}

	return account.Balance, nil
}

func (s *accountService) Deposit(accountID string, amount int) (*models.Account, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	account, err := s.accountRepo.GetByID(accountID)
	if err == nil {
		// Conta existe
		account.Balance += amount
		if err := s.accountRepo.Update(account); err != nil {
			return nil, err
		}
		return account, nil
	}

	// Conta não existe, cria nova
	account = &models.Account{
		ID:      accountID,
		Balance: amount,
	}

	if err := s.accountRepo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

func (s *accountService) Withdraw(accountID string, amount int) (*models.Account, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, errors.New("account not found")
	}

	if account.Balance < amount {
		return nil, errors.New("insufficient funds")
	}

	account.Balance -= amount
	if err := s.accountRepo.Update(account); err != nil {
		return nil, err
	}

	return account, nil
}

// Transfer realiza uma transferência entre contas
func (s *accountService) Transfer(fromAccountID, toAccountID string, amount int) (*models.Account, *models.Account, error) {
	if amount <= 0 {
		return nil, nil, errors.New("amount must be positive")
	}

	// Verifica se a conta de origem existe
	if !s.accountRepo.Exists(fromAccountID) {
		return nil, nil, errors.New("origin account not found")
	}

	// Obtém a conta de origem
	fromAccount, err := s.accountRepo.GetByID(fromAccountID)
	if err != nil {
		return nil, nil, err
	}

	// Verifica se tem saldo suficiente
	if fromAccount.Balance < amount {
		return nil, nil, errors.New("insufficient funds")
	}

	// Atualiza conta de origem
	fromAccount.Balance -= amount
	err = s.accountRepo.Update(fromAccount)
	if err != nil {
		return nil, nil, err
	}

	// Processa conta de destino
	var toAccount *models.Account
	if s.accountRepo.Exists(toAccountID) {
		// Conta existe, atualiza o saldo
		toAccount, err = s.accountRepo.GetByID(toAccountID)
		if err != nil {
			// Rollback da conta de origem
			fromAccount.Balance += amount
			s.accountRepo.Update(fromAccount)
			return nil, nil, err
		}

		toAccount.Balance += amount
		err = s.accountRepo.Update(toAccount)
		if err != nil {
			// Rollback da conta de origem
			fromAccount.Balance += amount
			s.accountRepo.Update(fromAccount)
			return nil, nil, err
		}
	} else {
		// Conta não existe, cria nova
		toAccount = &models.Account{
			ID:      toAccountID,
			Balance: amount,
		}

		err = s.accountRepo.Create(toAccount)
		if err != nil {
			// Rollback da conta de origem
			fromAccount.Balance += amount
			s.accountRepo.Update(fromAccount)
			return nil, nil, err
		}
	}

	return fromAccount, toAccount, nil
}
