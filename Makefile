APP_NAME=user_items
BINARY=bin/$(APP_NAME)
MAIN=.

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
