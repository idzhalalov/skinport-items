package app

import (
	"encoding/json"
	"net/http"
	"user_items/internal/services"
)

type Handler struct {
	ServiceContainer *HandlerServicesContainer
}

type HandlerServicesContainer struct {
	ItemsService   *services.ItemsService
	BalanceService interface{}
}

func NewAppHandler(services *HandlerServicesContainer) *Handler {
	return &Handler{
		ServiceContainer: services,
	}
}

func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	itemsSrv := h.ServiceContainer.ItemsService
	res, err := itemsSrv.Get()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode("user_id: 1")
}
