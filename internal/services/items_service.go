package services

import (
	"time"
	"user_items/internal/domain/item"
	"user_items/internal/ports"
)

type ItemsService struct {
	CacheTTL      time.Duration
	CacheStorage  interface{}
	ItemsProvider ports.Items
}

func NewItemsService(cacheTTL time.Duration, cache interface{}, storageProvider ports.Items) *ItemsService {
	return &ItemsService{
		CacheTTL:      cacheTTL,
		CacheStorage:  cache,
		ItemsProvider: storageProvider,
	}
}

func (s *ItemsService) Get() (item.Items, error) {
	// todo cache -> hit/miss

	res, err := s.ItemsProvider.Get(0, "", true) // todo <- cfg - currently all param are Skin Port defaults
	if err != nil {
		return nil, err // todo consider typed errors so that the handler would know which of 400/500 to return
	}

	// todo to res -> ToItemResponse -> res -> cache

	return res, nil
}

func (s *ItemsService) ToItemResponse(items item.Items) (item.ResponseItems, error) {
	return nil, nil
}
