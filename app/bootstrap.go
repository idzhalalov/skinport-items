package app

import (
	"database/sql"
	"github.com/redis/go-redis/v9"
	"net/http"
	"time"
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

func newCache(rdb *redis.Client) ports.ItemsCache {
	return adapters.NewRedisCache(rdb, time.Minute*5)
}

func newServicesContainer(client *http.Client, rdb *redis.Client, pg *sql.DB) *HandlerServicesContainer {
	itemsProv := newItemsProvMock() // SkinPort: itemsProv := newItemsProv(client)

	cacheProv := newCache(rdb) // Mock: return adapters.NewDummyCache()

	itemsService := services.NewItemsService(
		500,
		cacheProv,
		itemsProv,
	)

	balanceRepo := services.NewBalanceService(
		adapters.NewBalanceRepositoryPG(pg), // Mock: &adapters.MockBalanceRepository{},
	)

	return &HandlerServicesContainer{
		itemsService:   itemsService,
		balanceService: balanceRepo,
	}
}
