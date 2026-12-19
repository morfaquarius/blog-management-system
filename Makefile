.DEFAULT_GOAL := help

.PHONY: help fmt test vet check run todo db-up db-down migrate-create migrate-up migrate-down migrate-version compose-up compose-down compose-config docker-build env-reset test-integration test-db-create test-db-migrate

help: ## Показать доступные команды
	@printf "Доступные команды:\n"
	@printf "  make test                     Запустить тесты и проверить компиляцию пакетов\n"
	@printf "  make test-integration         Запустить интеграционные тесты\n"
	@printf "  make check                    Запустить тесты и go vet\n"
	@printf "  make run                      Применить миграции и запустить API локально (пока заглушка)\n"
	@printf "  make test-db-create           Создать тестовую БД, если она отсутствует\n"
	@printf "  make test-db-migrate          Применить миграции к тестовой БД\n"
	@printf "  make db-up                    Запустить PostgreSQL\n"
	@printf "  make db-down                  Остановить PostgreSQL, сохранив данные\n"
	@printf "  make migrate-create           name=NAME Создать пару SQL-файлов миграции\n"
	@printf "  make migrate-up               Применить новые миграции\n"
	@printf "  make migrate-down             Откатить одну последнюю миграцию (с подтверждением)\n"
	@printf "  make migrate-version          Показать версию схемы БД\n"
	@printf "  make compose-up               Запустить Compose-стек\n"
	@printf "  make compose-down             Остановить Compose-сервисы, сохранив volume БД\n"
	@printf "  make compose-config           Проверить конфигурацию Docker Compose\n"
	@printf "  make docker-build             Собрать Docker-образ API\n"
	@printf "  make env-reset                Удалить volumes проекта (с подтверждением)\n"

test: ## Запустить тесты и проверить компиляцию пакетов
	@go test ./...

test-integration: test-db-migrate ## Запустить интеграционные тесты
	@set -e; \
	set -a; \
	. ./.env; \
	set +a; \
	DB_NAME=blog_test_db go test -v -run '^TestNewPostgresDB_Integration$$' ./internal/database -args -integration; \
	DB_NAME=blog_test_db go test -v -run '^(TestUserRepo_CreateAndGet|TestUserRepo_Exists|TestPostRepo_CreateAndGet|TestPostRepo_GetAll|TestPostRepo_GetTotalCount|TestPostRepo_Exists|TestPostRepo_GetByAuthorID|TestPostRepo_GetTotalCountByAuthorID|TestCommentRepo_CreateAndGet|TestCommentRepo_GetByPostID|TestCommentRepo_GetCountByPostID)$$' ./internal/repository -args -integration

check: ## Запустить тесты и go vet
	@go test ./...
	@go vet ./...

run: migrate-up ## Применить миграции и запустить API локально (пока учебная заглушка)
	@go run ./cmd/api

test-db-create: ## Создать тестовую БД, если она отсутствует
	@set -e; \
	set -a; \
	. ./.env; \
	set +a; \
	if docker compose exec -T db psql -U "$$DB_USER" -d "$$DB_NAME" -tAc "SELECT 1 FROM pg_database WHERE datname = 'blog_test_db'" | grep -q 1; then \
		echo "Тестовая БД blog_test_db уже существует"; \
	else \
		docker compose exec -T db createdb -U "$$DB_USER" -O "$$DB_USER" blog_test_db; \
		echo "Тестовая БД blog_test_db создана"; \
	fi

test-db-migrate: test-db-create ## Применить миграции к тестовой БД
	@set -a; \
	. ./.env; \
	set +a; \
	DB_NAME=blog_test_db docker compose run --rm migrate up

db-up: ## Запустить PostgreSQL
	@docker compose up -d --wait db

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
