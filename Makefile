
BUILD_DIR=./build
APP_PKG=./cmd/gi
APP_BIN=gi
BUILD=$(shell git rev-parse --short HEAD)@$(shell date +%s)
CURRENT_OS := $(shell uname -s | tr '[:upper:]' '[:lower:]')
CURRENT_ARCH := $(shell uname -m | tr '[:upper:]' '[:lower:]')
LD_FLAGS=-ldflags "-X main.version=$(BUILD)"
GO_BUILD=CGO_ENABLED=0 go build $(LD_FLAGS)

.PHONY: build
build:
	$(GO_BUILD) -o $(BUILD_DIR)/$(APP_BIN) $(APP_PKG)

.PHONY: install
install:
	go install $(LD_FLAGS) $(APP_PKG)


.PHONY:
update:
	curl -sS https://www.toptal.com/developers/gitignore/api/list?format=json > assets/gitignore.json

.PHONY: format
format:
	go fix ./...
	go fmt ./...
	go vet ./...
	go get ./...
	go test ./...
	go mod tidy
	golangci-lint fmt --no-config --enable gofmt,goimports
	golangci-lint run --no-config --fix
	nilaway -include-pkgs="$(MODULE)" ./...
