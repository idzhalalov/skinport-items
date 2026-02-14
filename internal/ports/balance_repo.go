package ports

import "context"

type BalanceRepo interface {
	Withdraw(c context.Context, userId int, amount int64) (int64, error)
}
