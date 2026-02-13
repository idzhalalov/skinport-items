package main

import (
	"context"
	"user_items/app"
)

func main() {
	ctx := context.Background()
	app.Run(ctx)
}
