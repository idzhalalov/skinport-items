package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"user_items/internal/adapters"
	"user_items/internal/services"
)

func Run(ctx context.Context) {
	// todo app.cfg

	// todo init db con

	mux := http.NewServeMux()

	itemsProv := adapters.NewItemsSkinportMock(
		adapters.SkinportConfig{
			BaseURL:   "",
			AppID:     "",
			Currency:  "",
			TradeAble: "",
		})
	itemsService := services.NewItemsService(
		500,
		nil,
		itemsProv,
	)
	balanceRepo := services.NewBalanceService(
		&adapters.MockBalanceRepository{},
	)

	h := NewAppHandler(
		&HandlerServicesContainer{
			itemsService:   itemsService,
			balanceService: balanceRepo,
		})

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
