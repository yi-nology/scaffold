.PHONY: all build run dev dev-server dev-web install test clean gen-http-new gen-http-update hz-install smoke smoke-server

APP_VERSION ?= 1.4.0
GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
GIT_BRANCH ?= $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X github.com/oekit/core/version.Version=$(APP_VERSION) \
	-X github.com/oekit/core/version.BuildCommit=$(GIT_COMMIT) \
	-X github.com/oekit/core/version.BuildBranch=$(GIT_BRANCH) \
	-X github.com/oekit/core/version.BuildTime=$(BUILD_TIME)

all: build

build: build-web build-go

build-go:
	go build -ldflags "$(LDFLAGS)" -o bin/scaffold ./cmd/scaffold

build-server:
	go build -ldflags "$(LDFLAGS)" -o bin/scaffold-server ./cmd/server

build-web:
	cd web && npm install && npm run build

run: build
	./bin/scaffold --serve

run-server: build-server
	./bin/scaffold-server

dev:
	@echo "Starting development server..."
	@go run -ldflags "$(LDFLAGS)" ./cmd/server &

dev-cli:
	@go run -ldflags "$(LDFLAGS)" ./cmd/scaffold --serve

dev-web:
	cd web && npm run dev

install:
	go mod download
	cd web && npm install

test:
	go test ./...

clean:
	rm -rf bin/
	rm -rf web/dist/
	rm -rf web/node_modules/
	rm -rf cache/
	rm -rf data/

# CLI 端到端冒烟
smoke: build-go
	@rm -rf /tmp/scaffold-smoke-e2e && mkdir -p /tmp/scaffold-smoke-e2e
	./bin/scaffold list
	./bin/scaffold init smoke-app -t web -o /tmp/scaffold-smoke-e2e --set css_framework=none --yes
	@test -f /tmp/scaffold-smoke-e2e/smoke-app/package.json
	@echo "smoke OK: /tmp/scaffold-smoke-e2e/smoke-app"

# 服务端冒烟：health / templates / reload / metrics
smoke-server: build-server
	@rm -rf /tmp/scaffold-smoke-srv && mkdir -p /tmp/scaffold-smoke-srv
	@DB_ENABLE=false REDIS_ENABLE=false CACHE_DIR=/tmp/scaffold-smoke-srv PORT=19291 \
		./bin/scaffold-server > /tmp/scaffold-smoke-srv.log 2>&1 & echo $$! > /tmp/scaffold-smoke-srv.pid
	@for i in $$(seq 1 40); do \
		curl -sf -m 1 http://127.0.0.1:19291/ping >/dev/null 2>&1 && break; \
		sleep 0.2; \
	done
	@curl -sf -m 2 http://127.0.0.1:19291/ping | grep -q pong
	@curl -sf -m 2 http://127.0.0.1:19291/health | grep -q '"code":0'
	@curl -sf -m 2 http://127.0.0.1:19291/api/templates | grep -q '"code":0'
	@curl -sf -m 2 -X POST http://127.0.0.1:19291/api/templates/reload | grep -q '"code":0'
	@curl -sf -m 2 http://127.0.0.1:19291/metrics | head -1 | grep -q '# HELP'
	@curl -sf -m 2 http://127.0.0.1:19291/buildVersion | grep -q version
	@kill $$(cat /tmp/scaffold-smoke-srv.pid) 2>/dev/null || true
	@rm -f /tmp/scaffold-smoke-srv.pid
	@echo "smoke-server OK"

# Hz code generation
gen-http-new:
	@if [ -z "$(IDL)" ]; then echo "Usage: make gen-http-new IDL=scaffold.proto"; exit 1; fi
	./scripts/gen.sh hz-new $(IDL)

gen-http-update:
	@if [ -z "$(IDL)" ]; then echo "Usage: make gen-http-update IDL=scaffold.proto"; exit 1; fi
	./scripts/gen.sh hz-update $(IDL)

hz-install:
	go install github.com/cloudwego/hertz/cmd/hz@latest
