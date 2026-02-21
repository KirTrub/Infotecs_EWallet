package services

import (
	"context"
	"fmt"

	"github.com/KirTrub/Infotecs_EWallet/internal/apperrors"
	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/KirTrub/Infotecs_EWallet/internal/repo"
)

type TransactionService struct {
	repo *repo.Repository
}

func NewTransactionService(repo *repo.Repository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) Send(ctx context.Context, tr models.Transaction) error {

	if tr.Amount < 0 {
		return apperrors.ErrInvalidAmount
	}
	if tr.From == tr.To {
		return apperrors.ErrSameWallets
	}

	err := s.repo.Transaction.Send(ctx, tr)
	if err != nil {
		if err := s.repo.TransactionStamp.CreateStamp(ctx, tr, "Failed"); err != nil {
			fmt.Println(err)
			return err
		}
		return err
	}

	if err := s.repo.TransactionStamp.CreateStamp(ctx, tr, "Ok"); err != nil {
		return err
	}

	return nil
}

func (s *TransactionService) GetLast(ctx context.Context, count int) ([]models.Transaction_stamp, error) {
	return s.repo.TransactionStamp.GetLast(ctx, count)
}
