# GateDock local development helpers.
# Primary entry: `make` builds the Console, Core Docked Apps, and the Go binary.
# `make dev` starts the live-reload workflow (see docs/dev-mode.md).

.PHONY: all build console core-apps embed dev dev-compose help test

all: build

# Production-style single binary: frontend bundles first, then Go.
build: embed
	go build -o gatedock ./cmd/gatedock

console:
	cd web/console && npm install && npm run build

core-apps:
	cd web/core-apps && npm install && npm run build

# Copy Console dist into the embed directory. core-apps `npm run build`
# already copies mounted bundles into internal/core/ui/.
embed: console core-apps
	rm -rf cmd/gatedock/console
	mkdir -p cmd/gatedock/console
	cp -R web/console/dist/. cmd/gatedock/console/

test:
	go test ./...

# Local Go Gateway + calculators + Console Vite + calc-react / Core Docked Apps HMR.
# Optional: AIR=1 for Go auto-reload via Air (.air.toml).
dev:
	./scripts/dev.sh $(if $(AIR),--air,)

# Backend in Compose (Docker or nerdctl); Console Vite on the host.
dev-compose:
	./scripts/dev.sh --compose

help:
	@echo "make              - build Console + core-apps, then gatedock binary"
	@echo "make test         - go test ./..."
	@echo "make dev          - local Go + calculators + Vite Console (+ calc-react / Core Apps HMR)"
	@echo "make dev AIR=1    - same, with optional Air Go auto-reload"
	@echo "make dev-compose  - compose backend + host Vite Console"
	@echo "See docs/dev-mode.md for details."
