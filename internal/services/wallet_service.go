package services

import (
	"context"

	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/KirTrub/Infotecs_EWallet/internal/repo"
)

type WalletService struct {
	repo *repo.Repository
}

func NewWalletService(repo *repo.Repository) *WalletService {
	return &WalletService{repo: repo}
}

func (s *WalletService) GetWallet(ctx context.Context, id string) (models.Wallet, error) {
	return s.repo.Wallet.GetWallet(ctx, id)
}

func (s *WalletService) GetAll(ctx context.Context) ([]models.Wallet, error) {
	return s.repo.Wallet.GetAll(ctx)
}
