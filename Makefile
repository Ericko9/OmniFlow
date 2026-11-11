# =============================================================================
# OmniFlow Monorepo Makefile
# =============================================================================

.PHONY: help up down ps logs test lint clean

help: ## Tampilkan daftar perintah Makefile yang tersedia
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

up: ## Jalankan seluruh infrastruktur lokal (PostgreSQL, Redis, RabbitMQ, pgAdmin)
	docker compose up -d

down: ## Hentikan seluruh container infrastruktur lokal
	docker compose down

ps: ## Lihat status container yang berjalan
	docker compose ps

logs: ## Tampilkan live logs dari seluruh container
	docker compose logs -f

test: ## Jalankan seluruh unit tests di packages dan services
	@echo "Running Go tests across workspace..."
	@for mod in $$(find packages services -name "go.mod" -exec dirname {} \;); do \
		echo "==> Testing $$mod"; \
		(cd $$mod && go test -v -race ./...) || exit 1; \
	done

lint: ## Jalankan static code analysis & linter (Go, Python, JS/TS)
	@echo "Running Go vet..."
	@for mod in $$(find packages services -name "go.mod" -exec dirname {} \;); do \
		(cd $$mod && go vet ./...) || exit 1; \
	done
	@if command -v ruff >/dev/null 2>&1; then ruff check .; fi

clean: ## Bersihkan file artifact build dan cache
	rm -rf bin/ dist/ .turbo/ coverage.out
