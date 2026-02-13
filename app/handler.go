package app

import (
	"encoding/json"
	"net/http"
	"user_items/internal/ports"
)

type Handler struct {
	ServiceContainer *HandlerServiceContainer
}

type HandlerServiceContainer struct {
	ItemsService   ports.Items
	BalanceService interface{}
}

func NewAppHandler(services *HandlerServiceContainer) *Handler {
	return &Handler{
		ServiceContainer: services,
	}
}

func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	itemsSrv := h.ServiceContainer.ItemsService
	res, err := itemsSrv.Get(0, "", true) // todo <- cfg - currently all param are Skin Port defaults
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
