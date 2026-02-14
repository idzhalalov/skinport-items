package app

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"log"
	"net/http"
	"os"
	"time"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Run(ctx context.Context) {
	// todo app.cfg
	redisAddr := getenv("REDIS_ADDR", "localhost:6379")
	pgDsn := getenv("POSTGRES_DSN", "postgres://user:password@localhost:5432/user_items?sslmode=disable")
	port := getenv("APP_PORT", "8080")

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf(redisAddr),
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping failed: %v", err)
	}

	pg, err := sql.Open("pgx", pgDsn)
	if err != nil {
		log.Fatalf("sql.Open failed: %v", err)
	}
	pg.SetMaxOpenConns(5)
	pg.SetMaxIdleConns(5)
	pg.SetConnMaxLifetime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := pg.PingContext(ctx); err != nil {
		_ = pg.Close()
		log.Fatalf("Database ping failed: %v", err)
	}

	mux := http.NewServeMux()
	h := NewAppHandler(newServicesContainer(client, rdb, pg))

	// todo add supported methods explicitly
	mux.HandleFunc("/api/v1/items", h.Items)
	mux.HandleFunc("/api/v1/balance/transactions", h.Balance)

	server := http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	fmt.Println("App running on port", server.Addr)
	e := server.ListenAndServe()

	if e != nil {
		log.Fatalf(e.Error())
	}
}
