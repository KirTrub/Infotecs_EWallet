package repo

import (
	"context"

	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/jmoiron/sqlx"
)

type Wallet interface {
	GetWallet(ctx context.Context, id string) (models.Wallet, error)
	GetAll(ctx context.Context) ([]models.Wallet, error)
}

type Transaction interface {
	Send(ctx context.Context, transaction models.Transaction) error
}

type TransactionStamp interface {
	CreateStamp(ctx context.Context, ts models.Transaction, status string) error
	GetLast(ctx context.Context, count int) ([]models.Transaction_stamp, error)
}

type Repository struct {
	Wallet
	Transaction
	TransactionStamp
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		NewWalletPostgres(db),
		NewTransactionPostgres(db),
		NewTransactionStampPostgres(db),
	}
}
