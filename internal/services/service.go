package services

import (
	"context"

	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/KirTrub/Infotecs_EWallet/internal/repo"
)

type Wallet interface {
	GetWallet(ctx context.Context, id string) (models.Wallet, error)
	GetAll(ctx context.Context,) ([]models.Wallet, error)
}

type Transaction interface {
	Send(ctx context.Context,transaction models.Transaction) error
	GetLast(ctx context.Context, count int) ([]models.Transaction_stamp, error)
}

type Service struct {
	Wallet
	Transaction
}

func NewService(repo *repo.Repository) *Service {
	return &Service{
		NewWalletService(repo),
		NewTransactionService(repo),
	}
}
