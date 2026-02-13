package app

import (
	"encoding/json"
	"net/http"
)

func getItems(w http.ResponseWriter, r *http.Request) {
	// get the service

	// do the job

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode("items: []")
}

func getBalance(w http.ResponseWriter, r *http.Request) {

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode("user_id: 1")
}
