package balance

type WithdrawRequest struct {
	UserId   int     `json:"user_id"`
	Type     string  `json:"type"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}
