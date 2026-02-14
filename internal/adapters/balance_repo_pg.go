package adapters

import (
	"context"
	"database/sql"
	"errors"
)

type BalanceRepositoryPG struct {
	db *sql.DB
}

func NewBalanceRepositoryPG(db *sql.DB) *BalanceRepositoryPG {
	return &BalanceRepositoryPG{db: db}
}

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrUserNotFound      = errors.New("user not found")
)

const qGetBalance = `SELECT balance_cents FROM users WHERE id=$1 FOR UPDATE`
const qUpdateUserBalance = `UPDATE users SET balance_cents=$2 WHERE id=$1`
const qInsertTransaction = `
	INSERT INTO 
		balance_transactions (user_id, amount_cents, balance_before_cents, balance_after_cents)
	VALUES ($1,$2,$3,$4)
	RETURNING balance_after_cents
`

func (r *BalanceRepositoryPG) Withdraw(c context.Context, userId int, amountCents int64) (int64, error) {
	tx, err := r.db.BeginTx(c, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var before int64
	err = tx.QueryRowContext(c, qGetBalance, userId).Scan(&before)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrUserNotFound
	}
	if err != nil {
		return 0, err
	}

	if before < amountCents {
		return 0, ErrInsufficientFunds
	}

	after := before - amountCents

	if _, err := tx.ExecContext(c, qUpdateUserBalance, userId, after); err != nil {
		return 0, err
	}

	var balance int64
	err = tx.QueryRowContext(c, qInsertTransaction, userId, amountCents, before, after).Scan(&balance)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return balance, nil
}
