package app

import (
	"encoding/json"
	"net/http"
	"user_items/internal/domain/balance"
	"user_items/internal/services"
)

type Handler struct {
	serviceContainer *HandlerServicesContainer
}

type HandlerServicesContainer struct {
	itemsService   *services.ItemsService
	balanceService *services.BalanceService
}

func NewAppHandler(services *HandlerServicesContainer) *Handler {
	return &Handler{
		serviceContainer: services,
	}
}

type BalanceService interface {
	FromRequest(r *http.Request) (balance.WithdrawRequest, error)
	ValidateIdempotencyKey(r *http.Request) error
	ToCents(amount float64) (int64, error)
	FromCents(cents int64) float64
	Withdraw(userId int, amountCents int64) (int64, error)
}

func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	// http GET
	res, err := h.serviceContainer.itemsService.Get(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	// http POST
	err := h.serviceContainer.balanceService.ValidateIdempotencyKey(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req, err := h.serviceContainer.balanceService.FromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	amountCents, err := h.serviceContainer.balanceService.ToCents(req.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newBalanceCents, err := h.serviceContainer.balanceService.Withdraw(r.Context(), req.UserId, amountCents)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res := balance.WithdrawResponse{
		UserId:     req.UserId,
		Type:       req.Type,
		Amount:     req.Amount,
		Currency:   req.Currency,
		NewBalance: h.serviceContainer.balanceService.FromCents(newBalanceCents),
	}

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
