SHELL := /bin/sh
export GOCACHE ?= $(CURDIR)/.build/cache
GOFLAGS_BUILD := -tags sqlite_fts5
.PHONY: all install frontend server run desktop mac cross test integration browser check format linux-x64
all: server desktop
install:
	cd frontend && npm ci --no-audit --no-fund
frontend:
	cd frontend && npm run build
# The default macOS filesystem treats learnmind and LearnMind as one file.
server: frontend
	go build $(GOFLAGS_BUILD) -o bin/learnmind-server ./cmd/server
	sh scripts/check-entry.sh bin/learnmind-server server
run: server
	./bin/learnmind-server
ifeq ($(shell uname -s),Darwin)
desktop: mac
endif
desktop: frontend
	go build -tags "desktop production sqlite_fts5 $(if $(filter Linux,$(shell uname -s)),webkit2_41)" -o bin/LearnMind ./cmd/desktop
	sh scripts/check-entry.sh bin/LearnMind desktop
mac: frontend
	sh scripts/build-mac.sh
cross: frontend
	go mod vendor -o .build/vendor
	docker build -f scripts/Dockerfile.build --output type=local,dest=.build/cross .
linux-x64: frontend
	go mod vendor -o .build/vendor
	docker build --platform=linux/amd64 -f scripts/Dockerfile.linux --output type=local,dest=.build/linux-amd64 .
test:
	go test $(GOFLAGS_BUILD) -count=1 ./...
	go vet $(GOFLAGS_BUILD) ./...
integration:
	sh scripts/integration.sh
browser: server
	sh scripts/browser-test.sh
check: server test integration
format:
	cd frontend && node_modules/.bin/prettier --write src e2e vite.config.ts playwright.config.ts
	gofmt -w cmd internal web/embed.go

