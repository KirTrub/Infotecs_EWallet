package repo

import (
	"context"

	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/jmoiron/sqlx"
)

type TransactionStampPostgres struct {
	db *sqlx.DB
}

func NewTransactionStampPostgres(db *sqlx.DB) *TransactionStampPostgres {
	return &TransactionStampPostgres{db: db}
}

func (t *TransactionStampPostgres) CreateStamp(ctx context.Context, stamp models.Transaction, status string) error {
	if _, err := t.db.ExecContext(ctx, 
		`INSERT INTO transactions ("from", "to", amount, status) VALUES ($1, $2, $3, $4)`, stamp.From, stamp.To, stamp.Amount, status); err != nil {
		return err
	}
	return nil
}

func (t *TransactionStampPostgres) GetLast(ctx context.Context, count int) ([]models.Transaction_stamp, error) {
	var transactions []models.Transaction_stamp
	if err := t.db.SelectContext(ctx, &transactions, "SELECT * FROM transactions LIMIT $1", count); err != nil {
		return []models.Transaction_stamp{}, err
	}
	return transactions, nil
}
