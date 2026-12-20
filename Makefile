default: build

build:
	go build -v ./...

dev:
	go run . --debug

docs:
	cd tools; go generate ./...

install: build
	go install -v ./...

tidy:
	go mod tidy

test:
	go test ./...

vet:
	go vet ./...

.PHONY: build dev docs install tidy test vet
