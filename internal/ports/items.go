package ports

import "user_items/internal/domain/item"

type Items interface {
	Get(appId int64, cur string, tradeAble bool) (item.Items, error)
}
