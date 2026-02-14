package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"user_items/internal/domain/balance"
)

type BalanceService struct {
}

func NewBalanceService() *BalanceService {
	return nil
}

func (service *BalanceService) FromRequest(r *http.Request) (balance.WithdrawRequest, error) {
	var req balance.WithdrawRequest

	if r.Body == nil {
		return req, fmt.Errorf("empty request body")
	}
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		return req, fmt.Errorf("invalid json: %w", err)
	}

	if err := service.validate(&req); err != nil {
		return balance.WithdrawRequest{}, fmt.Errorf("invalid json: %w", err)
	}

	return req, nil
}

func (service *BalanceService) validate(req *balance.WithdrawRequest) error {
	if req.UserId <= 0 {
		return fmt.Errorf("invalid user_id")
	}

	if req.Amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	if req.Currency == "" {
		return fmt.Errorf("currency is required")
	}

	switch req.Type {
	case "withdraw", "deposit":
	default:
		return fmt.Errorf("invalid type, must be 'withdraw' or 'deposit'")
	}

	return nil
}

func (service *BalanceService) ValidateIdempotencyKey(r *http.Request) error {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return fmt.Errorf("missing Idempotency-Key header")
	}

	// todo implement here: check, races etc

	return nil
}
