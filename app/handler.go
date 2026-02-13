package app

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	ServiceContainer *HandlerServiceContainer
}

type HandlerServiceContainer struct {
	ItemsService   interface{}
	BalanceService interface{}
}

func NewAppHandler(services *HandlerServiceContainer) *Handler {
	return &Handler{
		ServiceContainer: services,
	}
}

func (h *Handler) Items(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	// get the service

	// do the job

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode("items: []")
}

func (h *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	// todo HTTP method matching

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode("user_id: 1")
}
