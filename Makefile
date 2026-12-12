.DEFAULT_GOAL := help

.PHONY: help fmt test vet check run todo db-up db-down migrate-create migrate-up migrate-down migrate-version compose-up compose-down compose-config docker-build env-reset test-integration

help: ## Показать доступные команды
	@printf "Доступные команды:\n"
	@printf "  make fmt            Форматировать Go-файлы\n"
	@printf "  make test           Запустить тесты и проверить компиляцию пакетов\n"
	@printf "  test-integration    Запустить интеграционный тест на проверку соединения с запущенной БД\n"
	@printf "  make vet            Запустить go vet\n"
	@printf "  make check          Запустить тесты и go vet\n"
	@printf "  make run            Применить миграции и запустить API локально (пока заглушка)\n"
	@printf "  make todo           Показать TODO-комментарии в Go-коде\n"
	@printf "  make db-up          Запустить PostgreSQL\n"
	@printf "  make db-down        Остановить PostgreSQL, сохранив данные\n"
	@printf "  make migrate-create name=NAME Создать пару SQL-файлов миграции\n"
	@printf "  make migrate-up     Применить новые миграции\n"
	@printf "  make migrate-down   Откатить одну последнюю миграцию (с подтверждением)\n"
	@printf "  make migrate-version Показать версию схемы БД\n"
	@printf "  make compose-up     Запустить Compose-стек\n"
	@printf "  make compose-down   Остановить Compose-сервисы, сохранив volume БД\n"
	@printf "  make compose-config Проверить конфигурацию Docker Compose\n"
	@printf "  make docker-build   Собрать Docker-образ API\n"
	@printf "  make env-reset      Удалить volumes проекта (с подтверждением)\n"

fmt: ## Форматировать Go-файлы
	@go fmt ./...

test: ## Запустить тесты и проверить компиляцию пакетов
	@go test ./...

test-integration: ## Запустить интеграционный тест на проверку соединения с запущенной БД
	@go test -v -tags=integration -run ^TestNewPostgresDB_Integration$ ./internal/database

vet: ## Запустить go vet
	@go vet ./...

check: ## Запустить тесты и go vet
	@go test ./...
	@go vet ./...

run: migrate-up ## Применить миграции и запустить API локально (пока учебная заглушка)
	@go run ./cmd/api

todo: ## Показать TODO-комментарии в Go-коде
	@grep -RIn --include='*.go' 'TODO' cmd internal; result=$$?; \
	if [ $$result -gt 1 ]; then exit $$result; fi

db-up: ## Запустить PostgreSQL
	@docker compose up -d db

db-down: ## Остановить PostgreSQL, сохранив volume с данными
	@docker compose stop db

migrate-create: ## Создать up/down SQL-файлы: make migrate-create name=add_users
	@test -n "$(name)" || (echo "Укажите имя: make migrate-create name=add_users" && exit 1)
	@docker compose run --rm --no-deps --entrypoint migrate migrate create -ext sql -dir /migrations -seq "$(name)"

migrate-up: ## Применить все новые миграции через golang-migrate CLI
	@docker compose run --rm migrate up

migrate-down: ## Откатить одну миграцию после подтверждения
	@printf "Откатить одну последнюю миграцию? Это может удалить данные. [y/N]: "; \
	read ans; \
	case "$$ans" in \
		y|Y|yes|YES) docker compose run --rm migrate down 1 ;; \
		*) echo "Откат отменен" ;; \
	esac

migrate-version: ## Показать версию примененной схемы и dirty-состояние
	@docker compose run --rm migrate version

compose-up: ## Запустить Compose-стек (включая migration job)
	@docker compose up --build

env-reset: ## Удалить все Docker volumes проекта
	@printf "Удалить все Docker volumes проекта (включая данные БД)? Данные будут потеряны! [y/N]: "; \
	read ans; \
	case "$$ans" in \
		y|Y|yes|YES) \
			docker compose down -v && \
			echo "Тома и окружение очищены" ;; \
		*) \
			echo "Очистка отменена" ;; \
	esac

compose-down: ## Остановить Compose-сервисы, сохранив volume БД
	@docker compose down

compose-config: ## Проверить конфигурацию Docker Compose
	@docker compose config --quiet

docker-build: ## Собрать Docker-образ API
	@docker build -t blog-management-system .
