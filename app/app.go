package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

func Run(ctx context.Context) {
	// todo app.cfg
	// todo init db con

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	mux := http.NewServeMux()
	h := NewAppHandler(newServicesContainer(client))

	// todo add supported methods explicitly
	mux.HandleFunc("/api/v1/items", h.Items)
	mux.HandleFunc("/api/v1/balance/transactions", h.Balance)

	server := http.Server{
		Addr:    ":8080", // todo <- cfg <- .env
		Handler: mux,
	}

	fmt.Println("App running on port", server.Addr)
	e := server.ListenAndServe()

	if e != nil {
		log.Fatalf(e.Error())
	}
}
