package adapters

import (
	"context"
	"user_items/internal/domain/item"
)

type DummyItemsCache struct {
}

func NewDummyCache() *DummyItemsCache {
	return &DummyItemsCache{}
}

func (cache *DummyItemsCache) Get(c context.Context, key string) ([]item.ResponseItem, error) {
	return nil, nil
}

func (cache *DummyItemsCache) Set(c context.Context, key string, value []item.ResponseItem) error {
	return nil
}
