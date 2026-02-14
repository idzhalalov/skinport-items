package app

import (
	"net/http"
	"user_items/internal/adapters"
	"user_items/internal/ports"
	"user_items/internal/services"
)

func newItemsProvMock() ports.ItemsProvider {
	return adapters.NewItemsSkinportMock(
		adapters.SkinportConfig{
			BaseURL:   "",
			AppID:     "",
			Currency:  "",
			TradeAble: "",
		})
}

func newItemsProv(client *http.Client) ports.ItemsProvider {
	cfg := adapters.SkinportConfig{
		BaseURL:   "https://api.skinport.com/v1/items",
		AppID:     "",
		Currency:  "",
		TradeAble: "",
	}

	return adapters.NewItemsProviderSkinport(cfg, client)
}

func newServicesContainer(client *http.Client) *HandlerServicesContainer {
	//itemsProv := newItemsProvMock()
	itemsProv := newItemsProv(client)

	itemsService := services.NewItemsService(
		500,
		nil,
		itemsProv,
	)

	balanceRepo := services.NewBalanceService(
		&adapters.MockBalanceRepository{},
	)

	return &HandlerServicesContainer{
		itemsService:   itemsService,
		balanceService: balanceRepo,
	}
}
