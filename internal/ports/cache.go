package ports

import (
	"context"
	"user_items/internal/domain/item"
)

type ItemsCache interface {
	Get(c context.Context, key string) ([]item.ResponseItem, error)
	Set(c context.Context, key string, value []item.ResponseItem) error
}
