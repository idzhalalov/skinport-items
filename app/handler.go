package app

import (
	"encoding/json"
	"net/http"
	"user_items/internal/domain/balance"
	"user_items/internal/services"
)

type Handler struct {
	ServiceContainer *HandlerServicesContainer
}

type HandlerServicesContainer struct {
	ItemsService   *services.ItemsService
	BalanceService *services.BalanceService
}

func NewAppHandler(services *HandlerServicesContainer) *Handler {
	return &Handler{
		ServiceContainer: services,
	}
}

type BalanceService interface {
	FromRequest(r *http.Request) (balance.WithdrawRequest, error)
	ValidateIdempotencyKey(r *http.Request) error
	ToCents(amount float64) (int64, error)
	FromCents(cents int64) float64
}

func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	// http GET
	res, err := h.ServiceContainer.ItemsService.Get()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	// http POST
	err := h.ServiceContainer.BalanceService.ValidateIdempotencyKey(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req, err := h.ServiceContainer.BalanceService.FromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	amountCents, err := h.ServiceContainer.BalanceService.ToCents(req.Amount)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// todo withdraw

	// todo from cents

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(req)
}
