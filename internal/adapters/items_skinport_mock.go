package adapters

import (
	"context"
	"math/rand"
	"time"
	"user_items/internal/domain/item"
)

type ItemsSkinportMock struct {
	cfg SkinportConfig
}

func NewItemsSkinportMock(cfg SkinportConfig) *ItemsSkinportMock {
	return &ItemsSkinportMock{cfg: cfg}
}

func (isp *ItemsSkinportMock) Get(c context.Context) (item.Items, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	names := []string{
		"AK-47 | Aquamarine Revenge (Battle-Scarred)",
		"M4A1-S | Hyper Beast (Field-Tested)",
		"AWP | Asiimov (Well-Worn)",
		"Desert Eagle | Blaze (Factory New)",
		"Glock-18 | Fade (Minimal Wear)",
	}

	count := r.Intn(3) + 3 // 3–5 items

	var items item.Items
	now := time.Now().Unix()

	for i := 0; i < count; i++ {
		basePrice := float64(r.Intn(2000)+500) / 100 // 5.00 – 25.00

		items = append(items, item.SkinportItem{
			MarketHashName: names[r.Intn(len(names))],
			Currency:       "EUR",
			SuggestedPrice: basePrice,
			ItemPage:       "https://example.com/item/mock",
			MarketPage:     "https://example.com/market/mock",
			MinPrice:       basePrice * 0.85,
			MaxPrice:       basePrice * 1.25,
			MeanPrice:      basePrice * 0.95,
			MedianPrice:    basePrice,
			Quantity:       r.Intn(50) + 1,
			CreatedAt:      now - int64(r.Intn(100000)),
			UpdatedAt:      now,
		})
	}

	return items, nil
}
