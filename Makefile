.PHONY: dev-server dev-web build-web build build-all docker-buildx test clean

BINARY_NAME := xmhub
DIST_DIR := bin
IMAGE_NAME ?= xm-hub:latest

dev-server:
	go run ./cmd/xmhub server

dev-web:
	pnpm --dir web dev

build-web:
	pnpm --dir web install
	pnpm --dir web exec tsc --noEmit
	pnpm --dir web build

build: build-web
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME) ./cmd/xmhub

build-all: build-web
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64           go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/xmhub
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64           go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/xmhub
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm   GOARM=7   go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-linux-armv7 ./cmd/xmhub
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64           go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/xmhub
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64           go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/xmhub
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64           go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/xmhub
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64           go build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/$(BINARY_NAME)-windows-arm64.exe ./cmd/xmhub

docker-buildx:
	docker buildx build --platform linux/amd64,linux/arm64,linux/arm/v7 -f deploy/Dockerfile -t $(IMAGE_NAME) .

test:
	go test -race -v ./...

clean:
	rm -rf $(DIST_DIR)
