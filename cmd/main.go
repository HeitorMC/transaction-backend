package main

import (
	"github.com/HeitorMC/transaction-backend/config"
	"github.com/HeitorMC/transaction-backend/internal/router"
)

func main() {

	logger := config.GetLogger("main")

	err := config.Init()
	if err != nil {
		logger.Errorf("Error initializing config: %v", err)
		return
	}

	router.Initialize()
}
