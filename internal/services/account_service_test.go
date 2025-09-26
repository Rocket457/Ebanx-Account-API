package services

import (
	"bank-api/internal/repositories"
	"testing"
)

func TestAccountService_Deposit(t *testing.T) {
	repo := repositories.NewMemoryAccountRepository()
	service := NewAccountService(repo)

	// Test creating new account
	account, err := service.Deposit("100", 50)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if account.ID != "100" {
		t.Errorf("expected account ID to be 100, got %s", account.ID)
	}
	if account.Balance != 50 {
		t.Errorf("expected balance to be 50, got %d", account.Balance)
	}

	// Test depositing to existing account
	account, err = service.Deposit("100", 30)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if account.Balance != 80 {
		t.Errorf("expected balance to be 80, got %d", account.Balance)
	}
}

func TestAccountService_Withdraw(t *testing.T) {
	repo := repositories.NewMemoryAccountRepository()
	service := NewAccountService(repo)

	// Create account first
	service.Deposit("100", 50)

	// Test successful withdrawal
	account, err := service.Withdraw("100", 20)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if account.Balance != 30 {
		t.Errorf("expected balance to be 30, got %d", account.Balance)
	}

	// Test withdrawal from non-existing account
	_, err = service.Withdraw("200", 10)
	if err == nil {
		t.Error("expected error for non-existing account")
	}

	// Test insufficient funds
	_, err = service.Withdraw("100", 50)
	if err == nil {
		t.Error("expected error for insufficient funds")
	}
}

func TestAccountService_Transfer(t *testing.T) {
	repo := repositories.NewMemoryAccountRepository()
	service := NewAccountService(repo)

	// Create origin account
	service.Deposit("100", 100)

	// Test successful transfer to new account
	fromAccount, toAccount, err := service.Transfer("100", "200", 30)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if fromAccount.Balance != 70 {
		t.Errorf("expected origin balance to be 70, got %d", fromAccount.Balance)
	}
	if toAccount.Balance != 30 {
		t.Errorf("expected destination balance to be 30, got %d", toAccount.Balance)
	}

	// Test transfer from non-existing account
	_, _, err = service.Transfer("300", "400", 10)
	if err == nil {
		t.Error("expected error for non-existing origin account")
	}
}

func TestAccountService_GetBalance(t *testing.T) {
	repo := repositories.NewMemoryAccountRepository()
	service := NewAccountService(repo)

	// Test non-existing account
	_, err := service.GetBalance("100")
	if err == nil {
		t.Error("expected error for non-existing account")
	}

	// Create account and test balance
	service.Deposit("100", 75)
	balance, err := service.GetBalance("100")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if balance != 75 {
		t.Errorf("expected balance to be 75, got %d", balance)
	}
}

func TestAccountService_Reset(t *testing.T) {
	repo := repositories.NewMemoryAccountRepository()
	service := NewAccountService(repo)

	// Create some accounts
	service.Deposit("100", 50)
	service.Deposit("200", 30)

	// Reset
	service.Reset()

	// Verify accounts are gone
	_, err := service.GetBalance("100")
	if err == nil {
		t.Error("expected error after reset")
	}
	_, err = service.GetBalance("200")
	if err == nil {
		t.Error("expected error after reset")
	}
}
