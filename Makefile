APP_NAME=user_items
BINARY=bin/$(APP_NAME)
MAIN=.

DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= user
DB_PASSWORD ?= password
DB_NAME ?= user_items

.PHONY: build run clean

build:
	mkdir -p bin
	go build -o $(BINARY) $(MAIN)

run:
	go run $(MAIN)

lint:
	golangci-lint run

clean:
	rm -rf bin

db-reset:
	PGPASSWORD=$(DB_PASSWORD) psql -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) -d $(DB_NAME) -f scripts/init_db.sql
