package ports

type BalanceRepo interface {
	Withdraw(userId int, amount int64) (int64, error)
}
