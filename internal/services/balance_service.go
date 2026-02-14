package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"user_items/internal/domain/balance"
	"user_items/internal/ports"
)

const centsMultiplier = 100

type BalanceService struct {
	repo ports.BalanceRepo
}

func NewBalanceService(repo ports.BalanceRepo) *BalanceService {
	return &BalanceService{
		repo: repo,
	}
}

func (s *BalanceService) FromRequest(r *http.Request) (balance.WithdrawRequest, error) {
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

	if err := s.validate(&req); err != nil {
		return balance.WithdrawRequest{}, fmt.Errorf("invalid json: %w", err)
	}

	return req, nil
}

func (s *BalanceService) validate(req *balance.WithdrawRequest) error {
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

func (s *BalanceService) ValidateIdempotencyKey(r *http.Request) error {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return fmt.Errorf("missing Idempotency-Key header")
	}

	// todo implement here: check, races etc

	return nil
}

func (s *BalanceService) ToCents(amount float64) (int64, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("amount must be greater than 0")
	}

	cents := math.Round(amount * centsMultiplier)

	if cents > math.MaxInt64 {
		return 0, fmt.Errorf("amount too large")
	}

	return int64(cents), nil
}

func (s *BalanceService) FromCents(cents int64) float64 {
	return float64(cents) / centsMultiplier
}

func (s *BalanceService) Withdraw(c context.Context, userId int, amountCents int64) (int64, error) {
	res, err := s.repo.Withdraw(c, userId, amountCents)
	if err != nil {
		return 0, err
	}
	return res, nil
}
