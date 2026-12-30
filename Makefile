# Auto-detect docker binary across PATH and common macOS app/runtime locations
DOCKER_BIN := $(shell command -v docker 2>/dev/null || \
	for p in \
		"/Applications/Docker.app/Contents/Resources/bin/docker" \
		"$(HOME)/.docker/bin/docker" \
		"$(HOME)/.orbstack/bin/docker" \
		"$(HOME)/.rd/bin/docker" \
		"/opt/homebrew/bin/docker" \
		"/usr/local/bin/docker"; do \
		if [ -x "$$p" ]; then echo "$$p"; break; fi; \
	done)

GO_BIN := $(shell command -v go 2>/dev/null || \
	for p in "/opt/homebrew/bin/go" "/usr/local/go/bin/go" "/usr/local/bin/go"; do \
		if [ -x "$$p" ]; then echo "$$p"; break; fi; \
	done)

COMPOSE ?= "$(DOCKER_BIN)" compose
DEV_FILES = -f docker-compose.yaml -f docker-compose.dev.yaml
BIN_DIR := bin
LOCAL_DIR := .local-run

.PHONY: help up up-prod up-local down down-v down-local logs logs-local status-local scale-workers test build-web build clean

help:
	@echo "company-evaluations targets:"
	@echo "  make up                 Start full dev stack (uses Docker Compose if docker is installed, else local SQLite + Go + SSR)"
	@echo "  make up-local           Start full stack natively without Docker (SQLite WAL + Go server + worker + Admin & Portal SSR)"
	@echo "  make down               Stop running Docker containers and/or local background processes"
	@echo "  make down-v             Stop containers and wipe volumes (or wipe ./data in local mode)"
	@echo "  make logs               Tail container or local process logs"
	@echo "  make up-prod            Build & start production Docker containers"
	@echo "  make scale-workers N=4  Scale multi-pod AI evaluation workers (Docker)"
	@echo "  make test               Run Go hexagonal unit tests and TypeScript SSR typechecks"
	@echo "  make build-web          Build client + SSR bundles for packages/fe-admin and packages/fe-client-portal"
	@echo "  make build              Build Go binaries (evals-server, evals-worker) + Vite SSR apps"

up:
	@if [ -n "$(DOCKER_BIN)" ]; then \
		$(COMPOSE) $(DEV_FILES) up -d; \
		echo "Admin SSR:         http://localhost:$${ADMIN_PORT:-5173}"; \
		echo "Client Portal SSR: http://localhost:$${CLIENT_PORTAL_PORT:-5174}"; \
		echo "Server API:        http://localhost:$${SERVER_PORT:-8080}"; \
	elif [ -n "$(GO_BIN)" ]; then \
		echo "Docker not found — starting Zero-Docker Local SQLite + SSR mode (make up-local)..."; \
		$(MAKE) up-local; \
	else \
		echo "Error: Neither 'docker' nor 'go' was found on this machine (/Applications/Docker.app is not installed)."; \
		echo ""; \
		echo "Choose one of these quick fixes:"; \
		echo "  1) Run natively WITHOUT Docker (recommended — uses built-in SQLite WAL):"; \
		echo "       brew install go && make up"; \
		echo ""; \
		echo "  2) Or install a container runtime (Colima / Docker Desktop / OrbStack):"; \
		echo "       brew install colima docker docker-compose && colima start && make up"; \
		exit 1; \
	fi

up-local:
	@if [ -z "$(GO_BIN)" ]; then \
		echo "Error: 'go' is required for Zero-Docker local mode. Install it with: brew install go"; \
		exit 1; \
	fi
	@$(MAKE) down-local >/dev/null 2>&1 || true
	@mkdir -p $(BIN_DIR) $(LOCAL_DIR) data/uploads
	@echo "Building Go backend binaries (evals-server & evals-worker)..."
	@cd packages/be-server && CGO_ENABLED=0 "$(GO_BIN)" build -o ../../$(BIN_DIR)/evals-server ./cmd/server
	@cd packages/be-worker && CGO_ENABLED=0 "$(GO_BIN)" build -o ../../$(BIN_DIR)/evals-worker ./cmd/worker
	@echo "Starting Go server (:8080), worker (:8081), Admin SSR (:5173), and Client Portal SSR (:5174)..."
	@ADDR=":$${SERVER_PORT:-8080}" DATA_DIR="./data" nohup ./$(BIN_DIR)/evals-server > $(LOCAL_DIR)/server.log 2>&1 & echo $$! > $(LOCAL_DIR)/server.pid
	@WORKER_ID="worker-local-1" WORKER_HEALTH_ADDR=":8081" DATA_DIR="./data" nohup ./$(BIN_DIR)/evals-worker > $(LOCAL_DIR)/worker.log 2>&1 & echo $$! > $(LOCAL_DIR)/worker.pid
	@(cd packages/fe-admin && exec env PORT="$${ADMIN_PORT:-5173}" SERVER_API_URL="http://127.0.0.1:$${SERVER_PORT:-8080}" CLIENT_PORTAL_URL="http://localhost:$${CLIENT_PORTAL_PORT:-5174}" node server.mjs > ../../$(LOCAL_DIR)/fe-admin.log 2>&1) & echo $$! > $(LOCAL_DIR)/fe-admin.pid
	@(cd packages/fe-client-portal && exec env PORT="$${CLIENT_PORTAL_PORT:-5174}" SERVER_API_URL="http://127.0.0.1:$${SERVER_PORT:-8080}" node server.mjs > ../../$(LOCAL_DIR)/fe-client-portal.log 2>&1) & echo $$! > $(LOCAL_DIR)/fe-client-portal.pid
	@sleep 2
	@echo ""
	@echo "Local stack running (SQLite WAL: ./data/evals.sqlite | Logs: $(LOCAL_DIR)/*.log):"
	@echo "  Admin SSR:         http://localhost:$${ADMIN_PORT:-5173}"
	@echo "  Client Portal SSR: http://localhost:$${CLIENT_PORTAL_PORT:-5174}/s/demo-northstar-2026"
	@echo "  Server API:        http://localhost:$${SERVER_PORT:-8080}/healthz"

down-local:
	@if [ -d "$(LOCAL_DIR)" ]; then \
		for f in $(LOCAL_DIR)/*.pid; do \
			if [ -f "$$f" ]; then \
				pid=$$(cat "$$f"); \
				kill "$$pid" 2>/dev/null || true; \
				rm -f "$$f"; \
			fi; \
		done; \
		echo "Stopped local background processes."; \
	fi

logs-local:
	@tail -n 50 -f $(LOCAL_DIR)/*.log

up-prod:
	@if [ -z "$(DOCKER_BIN)" ]; then echo "Error: docker not found."; exit 1; fi
	$(COMPOSE) up -d --build

scale-workers:
	@if [ -z "$(DOCKER_BIN)" ]; then echo "Error: docker not found."; exit 1; fi
	$(COMPOSE) $(DEV_FILES) up -d --scale worker=$${N:-3}

down:
	@if [ -d "$(LOCAL_DIR)" ] && ls $(LOCAL_DIR)/*.pid >/dev/null 2>&1; then $(MAKE) down-local; fi
	@if [ -n "$(DOCKER_BIN)" ]; then $(COMPOSE) $(DEV_FILES) down; fi

down-v:
	@if [ -d "$(LOCAL_DIR)" ] && ls $(LOCAL_DIR)/*.pid >/dev/null 2>&1; then $(MAKE) down-local; rm -rf data; fi
	@if [ -n "$(DOCKER_BIN)" ]; then $(COMPOSE) $(DEV_FILES) down -v; fi

logs:
	@if [ -d "$(LOCAL_DIR)" ] && ls $(LOCAL_DIR)/*.pid >/dev/null 2>&1; then \
		$(MAKE) logs-local; \
	elif [ -n "$(DOCKER_BIN)" ]; then \
		$(COMPOSE) $(DEV_FILES) logs -f; \
	else \
		echo "No active Docker or local stack found."; \
	fi

build-web:
	cd packages/fe-admin && npm install --no-audit --no-fund && npm run typecheck && npm run build
	cd packages/fe-client-portal && npm install --no-audit --no-fund && npm run typecheck && npm run build

test:
	@if [ -z "$(GO_BIN)" ]; then echo "Error: go not found. Install with: brew install go"; exit 1; fi
	cd packages/be-shared && "$(GO_BIN)" test -v ./...
	cd packages/be-server && "$(GO_BIN)" test -v ./...
	cd packages/be-worker && "$(GO_BIN)" test -v ./...
	cd packages/fe-admin && npm run typecheck
	cd packages/fe-client-portal && npm run typecheck

build: build-web
	@if [ -z "$(GO_BIN)" ]; then echo "Error: go not found. Install with: brew install go"; exit 1; fi
	mkdir -p $(BIN_DIR)
	cd packages/be-server && CGO_ENABLED=0 "$(GO_BIN)" build -trimpath -ldflags="-s -w" -o ../../$(BIN_DIR)/evals-server ./cmd/server
	cd packages/be-worker && CGO_ENABLED=0 "$(GO_BIN)" build -trimpath -ldflags="-s -w" -o ../../$(BIN_DIR)/evals-worker ./cmd/worker

clean: down-local
	rm -rf $(BIN_DIR) $(LOCAL_DIR) packages/fe-admin/dist packages/fe-client-portal/dist
