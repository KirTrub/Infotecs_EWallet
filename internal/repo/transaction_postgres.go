package repo

import (
	"context"

	"github.com/KirTrub/Infotecs_EWallet/internal/apperrors"
	"github.com/KirTrub/Infotecs_EWallet/internal/models"
	"github.com/jmoiron/sqlx"
)

type TransactionPostgres struct {
	db *sqlx.DB
}

func NewTransactionPostgres(db *sqlx.DB) *TransactionPostgres {
	return &TransactionPostgres{db: db}
}

func (t *TransactionPostgres) Send(ctx context.Context, tr models.Transaction) error {
	tx, err := t.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	//Проверка существования обоих кошельков
	var count int
	err = tx.QueryRowContext(ctx, `
		SELECT count(*)
	FROM wallets
	WHERE id IN ($1, $2);
	`, tr.From, tr.To).Scan(&count)

	if err != nil {
		return err
	}
	if count != 2 {
		return apperrors.ErrWalletNotFound
	}

	//Списание
	res, err := tx.ExecContext(ctx, `
		UPDATE wallets
		SET balance = balance - $1
		WHERE id = $2 and balance >= $3;
	`, tr.Amount, tr.From, tr.Amount)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return apperrors.ErrInsufficientFunds
	}

	//Зачисление
	res, err = tx.ExecContext(ctx, `
		UPDATE wallets
		SET balance = balance + $1
		WHERE id = $2;
	`, tr.Amount, tr.To)

	if err != nil {
		return err
	}

	rowsAffected, err = res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return apperrors.ErrInsufficientFunds
	}

	return tx.Commit()
}
