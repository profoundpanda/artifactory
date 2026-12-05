VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/profoundpanda/postview/internal/version.Version=$(VERSION)

.PHONY: build web runtime test lint dev docker clean

build: web runtime
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/postview ./cmd/postview

web:
	cd web && npm ci --no-audit --no-fund && npm run build && touch dist/.gitkeep

runtime:
	cd jsruntime && npm ci --no-audit --no-fund && npm run build

test:
	go test ./...

lint:
	go vet ./...
	cd web && npm run typecheck && npm run lint

dev:
	POSTVIEW_DEV_LOGIN=true POSTVIEW_DATA_DIR=./data go run ./cmd/postview serve

docker:
	docker build --build-arg VERSION=$(VERSION) -t postview:$(VERSION) .

clean:
	rm -rf bin
