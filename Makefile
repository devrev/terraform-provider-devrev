default: mocks build test docs tidy

build:
	go build -v ./...

dev: build
	go run . --debug

docs:
	cd tools; go generate ./...

mocks:
	go tool mockgen -package=common \
		-source=internal/common/client.go \
		-destination=internal/common/client_mock_test.go

tidy:
	go mod tidy
	go fix ./...

test:
	go test ./...

vet:
	go vet ./...

.PHONY: build dev docs mocks tidy test vet
