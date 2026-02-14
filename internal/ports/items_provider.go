package ports

import "user_items/internal/domain/item"

type ItemsProvider interface {
	Get(appId int64, cur string, tradeAble bool) (item.Items, error)
}
