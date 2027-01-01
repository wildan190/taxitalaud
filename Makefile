# Makefile Taxi Talaud — perkakas pengembang monorepo.
# Ketik `make` atau `make help` untuk melihat daftar target.

SHELL := /bin/bash
# --env-file .env wajib: bila tidak, docker compose mencari .env di folder file
# compose (infra/compose) dan variabel interpolasi (DOMAIN, POSTGRES_*, dll) kosong.
COMPOSE_DEV := docker compose --env-file .env -f infra/compose/docker-compose.dev.yml
COMPOSE_PROD := docker compose --env-file .env -f infra/compose/docker-compose.prod.yml

.DEFAULT_GOAL := help

.PHONY: help dev up down logs ps db-shell redis-cli seed run-api build-api \
	test-api test-go lint-api dev-admin android-build test-android \
	test-android-instrumented android-e2e test-android-e2e clean \
	prod-up prod-down prod-logs prod-build prod-ps prod-config prod-pull \
	lint-admin lint test-admin test ci

help: ## Tampilkan daftar target yang tersedia
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

dev: up ## Nyalakan stack dev (db, redis, api) di background

up: ## Jalankan stack dev (db, redis, api) di background
	$(COMPOSE_DEV) up -d

seed: ## Reset data uji Talaud pada stack dev (akun contoh + riwayat trip)
	$(COMPOSE_DEV) up -d db
	$(COMPOSE_DEV) exec -T db psql -v ON_ERROR_STOP=1 -U talaud -d talaud < infra/seed/dev_seed.sql

down: ## Hentikan stack dev dan hapus container (data tetap)
	$(COMPOSE_DEV) down

logs: ## Ikuti log stack dev
	$(COMPOSE_DEV) logs -f

ps: ## Tampilkan status container stack dev
	$(COMPOSE_DEV) ps

db-shell: ## Masuk ke psql pada container db
	$(COMPOSE_DEV) exec db psql -U talaud -d talaud

redis-cli: ## Buka redis-cli pada container redis
	$(COMPOSE_DEV) exec redis redis-cli

run-api: ## Jalankan API Go secara lokal (tanpa container)
	cd api-go && go run ./cmd/server

build-api: ## Build binary API Go ke api-go/bin/server
	cd api-go && go build -o bin/server ./cmd/server

test-go: ## Jalankan unit test API Go (alias: test-api)
	cd api-go && go test ./...

test-api: test-go ## (alias) Jalankan unit test API Go

lint-api: ## Periksa kode API Go dengan go vet
	cd api-go && go vet ./...

dev-admin: ## Jalankan server dev admin Nuxt (:3000)
	cd admin-taxitalaud && pnpm dev

android-build: ## Build APK debug aplikasi Android
	cd client && ./gradlew assembleDebug

test-android: ## Jalankan unit test (JVM) aplikasi Android
	cd client && ./gradlew testDebugUnitTest

test-android-instrumented: ## Jalankan instrumented test Android di emulator (connectedDebugAndroidTest)
	cd client && ./gradlew :app:connectedDebugAndroidTest

android-e2e: ## Jalankan E2E Maestro (butuh emulator + stack dev & seed)
	maestro test client/maestro

test-android-e2e: android-e2e ## (alias) Jalankan E2E Maestro aplikasi Android

lint-admin: ## Periksa kode + tipe panel admin Nuxt
	cd admin-taxitalaud && pnpm lint && pnpm typecheck

lint: lint-api lint-admin ## Jalankan seluruh pemeriksaan kode (vet Go + lint/typecheck admin)

test-admin: ## Jalankan unit test panel admin (Vitest)
	cd admin-taxitalaud && pnpm test

test: test-go test-admin test-android ## Jalankan seluruh unit test (Go, admin, Android)

ci: lint test ## Tiru pipeline CI lokal: lint + seluruh unit test (dry-run: make -n ci)

prod-up: ## Jalankan stack produksi (Caddy + API + Admin) di background
	$(COMPOSE_PROD) up -d --build

prod-down: ## Hentikan stack produksi (data tetap)
	$(COMPOSE_PROD) down

prod-logs: ## Ikuti log stack produksi
	$(COMPOSE_PROD) logs -f

prod-ps: ## Tampilkan status container stack produksi
	$(COMPOSE_PROD) ps

prod-build: ## Build image produksi tanpa menjalankan container
	$(COMPOSE_PROD) build

prod-pull: ## Tarik image produksi dari registry (GHCR) lalu jalankan stack
	$(COMPOSE_PROD) pull
	$(COMPOSE_PROD) up -d --no-build

prod-config: ## Validasi & tampilkan konfigurasi compose produksi
	$(COMPOSE_PROD) config

clean: ## Hentikan stack dev dan hapus volume data (pgdata, redisdata)
	$(COMPOSE_DEV) down -v
