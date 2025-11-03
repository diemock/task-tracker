.PHONY: build run test clean
BINARY=task-tracker

build:
	go build -o $(BINARY) main.go

run: build
	./$(BINARY)

test:
	go test ./... -v

clean:
	go clean
	rm -f $(BINARY)