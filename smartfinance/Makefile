.PHONY: build run test clean

APP_NAME = smartfinance
BUILD_DIR = ./build

build:
	@echo "Building $(APP_NAME)..."
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./internal/... -v

clean:
	rm -rf $(BUILD_DIR)

tidy:
	go mod tidy
	go mod verify

lint:
	golangci-lint run ./...
