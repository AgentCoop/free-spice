.PHONY: build test vet check fmt clean
build:
	mkdir -p bin
	go build -o bin/free-spice ./cmd/free-spice
	go build -o bin/free-spice-server ./cmd/free-spice-server

test:
	go test ./...

vet:
	go vet ./...

check: test vet

fmt:
	go fmt ./...

clean:
	rm -rf bin
