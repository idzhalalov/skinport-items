package adapters

type MockBalanceRepository struct{}

func (r *MockBalanceRepository) Withdraw(userId int, amount int64) (int64, error) {
	return 12500, nil
}
