package repositories

import (
	"bank-api/internal/models"
	"testing"
)

func TestMemoryAccountRepository_CreateAndGet(t *testing.T) {
	repo := NewMemoryAccountRepository()

	// Create account
	account := &models.Account{ID: "100", Balance: 50}
	err := repo.Create(account)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Get account
	retrieved, err := repo.GetByID("100")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if retrieved.ID != "100" {
		t.Errorf("expected ID to be 100, got %s", retrieved.ID)
	}
	if retrieved.Balance != 50 {
		t.Errorf("expected balance to be 50, got %d", retrieved.Balance)
	}
}

func TestMemoryAccountRepository_Update(t *testing.T) {
	repo := NewMemoryAccountRepository()

	// Create account
	account := &models.Account{ID: "100", Balance: 50}
	repo.Create(account)

	// Update account
	account.Balance = 75
	err := repo.Update(account)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Verify update
	retrieved, _ := repo.GetByID("100")
	if retrieved.Balance != 75 {
		t.Errorf("expected balance to be 75, got %d", retrieved.Balance)
	}
}

func TestMemoryAccountRepository_Exists(t *testing.T) {
	repo := NewMemoryAccountRepository()

	// Non-existing account
	if repo.Exists("100") {
		t.Error("expected account to not exist")
	}

	// Create account
	account := &models.Account{ID: "100", Balance: 50}
	repo.Create(account)

	// Existing account
	if !repo.Exists("100") {
		t.Error("expected account to exist")
	}
}

func TestMemoryAccountRepository_Reset(t *testing.T) {
	repo := NewMemoryAccountRepository()

	// Create some accounts
	repo.Create(&models.Account{ID: "100", Balance: 50})
	repo.Create(&models.Account{ID: "200", Balance: 30})

	// Reset
	repo.Reset()

	// Verify accounts are gone
	if repo.Exists("100") {
		t.Error("expected account 100 to not exist after reset")
	}
	if repo.Exists("200") {
		t.Error("expected account 200 to not exist after reset")
	}
}

func TestMemoryAccountRepository_Errors(t *testing.T) {
	repo := NewMemoryAccountRepository()

	// Test get non-existing account
	_, err := repo.GetByID("100")
	if err == nil {
		t.Error("expected error for non-existing account")
	}

	// Test update non-existing account
	account := &models.Account{ID: "100", Balance: 50}
	err = repo.Update(account)
	if err == nil {
		t.Error("expected error for updating non-existing account")
	}

	// Test create duplicate account
	repo.Create(account)
	err = repo.Create(account)
	if err == nil {
		t.Error("expected error for creating duplicate account")
	}
}
