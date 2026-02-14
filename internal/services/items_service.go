package services

import (
	"time"
	"user_items/internal/domain/item"
	"user_items/internal/ports"
)

type ItemsService struct {
	CacheTTL      time.Duration
	CacheStorage  interface{}
	ItemsProvider ports.ItemsProvider
}

func NewItemsService(cacheTTL time.Duration, cache interface{}, storageProvider ports.ItemsProvider) *ItemsService {
	return &ItemsService{
		CacheTTL:      cacheTTL,
		CacheStorage:  cache,
		ItemsProvider: storageProvider,
	}
}

func (s *ItemsService) Get() ([]item.ResponseItem, error) {
	// todo cache -> hit/miss

	resp, err := s.ItemsProvider.Get(0, "", true) // todo <- cfg - currently all param are Skin Port defaults
	if err != nil {
		return nil, err // todo consider typed errors so that the handler would know which of 400/500 to return
	}

	r, _ := s.ToItemResponse(resp)
	return r, nil
}

func (s *ItemsService) ToItemResponse(items item.Items) ([]item.ResponseItem, error) {
	r := make([]item.ResponseItem, 0, len(items))

	for _, it := range items {
		r = append(r, item.ResponseItem{
			Item: it,
			MinimalPrice: item.ResponseItemMinimalPrice{
				TradeablePrice:    41.23, // todo Item min price placeholder
				NonTradeablePrice: 42.44,
			},
		})
	}

	return r, nil
}
