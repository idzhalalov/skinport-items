package app

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"net/http"
	"time"
)

func Run(ctx context.Context) {
	// todo app.cfg
	// todo init db con

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("localhost:6379"), // todo <- cfg
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping failed: %v", err)
	}

	mux := http.NewServeMux()
	h := NewAppHandler(newServicesContainer(client, rdb))

	// todo add supported methods explicitly
	mux.HandleFunc("/api/v1/items", h.Items)
	mux.HandleFunc("/api/v1/balance/transactions", h.Balance)

	server := http.Server{
		Addr:    ":8080", // todo <- cfg <- .env
		Handler: mux,
	}

	fmt.Println("App running on port", server.Addr)
	e := server.ListenAndServe()

	if e != nil {
		log.Fatalf(e.Error())
	}
}
