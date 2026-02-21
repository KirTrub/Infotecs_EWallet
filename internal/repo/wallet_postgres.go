package repo

import (
	"context"

	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/jmoiron/sqlx"
)

type WalletPostgres struct {
	db *sqlx.DB
}

func NewWalletPostgres(db *sqlx.DB) *WalletPostgres {
	return &WalletPostgres{db: db}
}

func (w *WalletPostgres) GetWallet(ctx context.Context, id string) (models.Wallet, error) {
	var wallet models.Wallet
	if err := w.db.GetContext(ctx, &wallet, "SELECT * FROM wallets WHERE id = $1", id); err != nil {
		return models.Wallet{}, err
	}
	return wallet, nil
}

func (w *WalletPostgres) GetAll(ctx context.Context) ([]models.Wallet, error) {
	var wallets []models.Wallet
	if err := w.db.SelectContext(ctx, &wallets, "SELECT * FROM wallets"); err != nil {
		return []models.Wallet{}, err
	}
	return []models.Wallet{}, nil
}
