.PHONY: build run test test-unit test-integration lint fmt vet migrate-up docker-up docker-down clean

APP_NAME := go-crud
MAIN := ./internal/cmd/api

build:
	go build -o bin/$(APP_NAME) $(MAIN)

run: build
	./bin/$(APP_NAME)

test:
	go test ./... -v

test-unit:
	go test ./... -short -v

test-integration:
	go test ./... -run "TestRepository" -v

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

docker-up:
	docker compose up -d

docker-down:
	docker compose down -v

clean:
	rm -rf bin/
