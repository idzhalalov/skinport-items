package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

func Run(ctx context.Context) {
	// todo app.cfg

	// todo init db con

	mux := http.NewServeMux()
	h := NewAppHandler(
		&HandlerServiceContainer{
			ItemsService:   nil,
			BalanceService: nil,
		})

	// todo add supported methods explicitly
	mux.HandleFunc("/items", h.Items)
	mux.HandleFunc("/balance", h.Balance)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("App running on port", server.Addr)
	e := server.ListenAndServe()

	if e != nil {
		log.Fatalf(e.Error())
	}
}
