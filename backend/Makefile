.PHONY: run dev build swagger clean

run:
	go run cmd/server/main.go

dev:
	~/go/bin/air

build:
	go build -o bin/server cmd/server/main.go

swagger:
	~/go/bin/swag init -g cmd/server/main.go -o docs

clean:
	rm -rf bin/

test:
	go test ./...

deps:
	go mod download
	go mod tidy