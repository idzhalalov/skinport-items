package ports

import "user_items/internal/domain/item"

type Items interface {
	Get(userId int64) (item.Items, error)
}
