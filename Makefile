.PHONY: build run test lint fmt clean

BINARY_NAME=opsdoctor

build:
	go build -o $(BINARY_NAME) main.go

run:
	go run main.go

test:
	go test -v -race ./...

lint:
	golangci-lint run

fmt:
	go fmt ./...

clean:
	rm -f $(BINARY_NAME)
	go clean
