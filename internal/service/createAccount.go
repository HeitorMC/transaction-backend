package service

import (
	"github.com/HeitorMC/transaction-backend/config"
	"github.com/HeitorMC/transaction-backend/internal/models"
	"github.com/HeitorMC/transaction-backend/internal/repository"
)

func CreateAccount(account *models.Account) error {
	DB := config.GetDB()
	logger := config.GetLogger("createAccountService")

	accountRepository := repository.NewAccountRepository(DB)

	if err := accountRepository.Create(account); err != nil {
		logger.Errorf("failed to create account: %v", err)
		return err
	}

	return nil
}
