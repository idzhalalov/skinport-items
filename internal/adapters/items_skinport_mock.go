package adapters

import (
	"math/rand"
	"time"
	"user_items/internal/domain/item"
)

type ItemsSkinportMock struct {
	BaseUrl string
}

func (isp *ItemsSkinportMock) Get(userId int64) (item.Items, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	names := []string{
		"Dragon Shotgun",
		"Custom M16",
		"Fade Knife",
		"Nightmare AK47",
		"Crimson Rifle",
	}

	count := r.Intn(3) + 3 // 3–5 items

	var items item.Items

	for i := 0; i < count; i++ {
		items = append(items, item.Item{
			Id:   r.Int63(),
			Name: names[r.Intn(len(names))],
		})
	}

	return items, nil
}
