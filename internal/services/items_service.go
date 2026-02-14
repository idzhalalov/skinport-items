package services

import (
	"context"
	"time"
	"user_items/internal/domain/item"
	"user_items/internal/ports"
)

type ItemsService struct {
	CacheTTL      time.Duration
	CacheStorage  interface{}
	itemsProvider ports.ItemsProvider
}

func NewItemsService(cacheTTL time.Duration, cacheProvider interface{}, ip ports.ItemsProvider) *ItemsService {
	return &ItemsService{
		CacheTTL:      cacheTTL,
		CacheStorage:  cacheProvider,
		itemsProvider: ip,
	}
}

func (s *ItemsService) Get(c context.Context) ([]item.ResponseItem, error) {
	// todo cache -> hit/miss

	resp, err := s.itemsProvider.Get(c)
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
