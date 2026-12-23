# GateDock local development helpers.
# Primary entry: `make dev` (see docs/dev-mode.md).

.PHONY: dev dev-compose help

# Local Go Gateway + calculators + Console Vite (+ calc-react Vite HMR).
# Optional: AIR=1 for Go auto-reload via Air (.air.toml).
dev:
	./scripts/dev.sh $(if $(AIR),--air,)

# Backend in Compose (Docker or nerdctl); Console Vite on the host.
dev-compose:
	./scripts/dev.sh --compose

help:
	@echo "make dev          - local Go + calculators + Vite Console (+ calc-react HMR)"
	@echo "make dev AIR=1    - same, with optional Air Go auto-reload"
	@echo "make dev-compose  - compose backend + host Vite Console"
	@echo "See docs/dev-mode.md for details."
