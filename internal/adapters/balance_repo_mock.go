package adapters

import "context"

type MockBalanceRepository struct{}

func (r *MockBalanceRepository) Withdraw(c context.Context, userId int, amount int64) (int64, error) {
	return 12500, nil
}
