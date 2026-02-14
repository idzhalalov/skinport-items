package ports

import (
	"context"
	"user_items/internal/domain/item"
)

type ItemsProvider interface {
	Get(c context.Context) (item.Items, error)
}
