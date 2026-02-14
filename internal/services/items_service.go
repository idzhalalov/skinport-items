package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
	"user_items/internal/domain/item"
	"user_items/internal/ports"
)

type ItemsService struct {
	cacheTTL      time.Duration
	cache         ports.ItemsCache
	itemsProvider ports.ItemsProvider
}

func NewItemsService(cacheTTL time.Duration, cacheProvider ports.ItemsCache, ip ports.ItemsProvider) *ItemsService {
	return &ItemsService{
		cacheTTL:      cacheTTL,
		cache:         cacheProvider,
		itemsProvider: ip,
	}
}

func (s *ItemsService) Get(c context.Context) ([]item.ResponseItem, error) {

	// todo ideally cache key must be configured on the req query
	cacheKey := "skinport:items"
	if s.cache != nil {
		data, err := s.cache.Get(c, cacheKey)
		if err != nil && !errors.Is(redis.Nil, err) {
			return nil, err
		}

		if !errors.Is(redis.Nil, err) {
			fmt.Println("Cache hit!", cacheKey)
			return data, nil
		}
	}

	resp, err := s.itemsProvider.Get(c)
	if err != nil {
		return nil, err // todo consider typed errors so that the handler would know which of 400/500 to return
	}

	r, _ := s.ToItemResponse(resp)

	fmt.Println("Cache set!", cacheKey)
	err = s.cache.Set(c, cacheKey, r)
	if err != nil {
		return nil, err
	}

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
