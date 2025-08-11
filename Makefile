# Makefile для проекта Subscription Service

# Переменные
APP_NAME=subscription
BINARY_NAME=subscription
DOCKER_IMAGE=subscription-service
DOCKER_TAG=latest

# Go команды
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Директории
BUILD_DIR=build
DOCS_DIR=docs

# Цвета для вывода
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[1;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

.PHONY: all build clean test coverage deps fmt vet run dev docker-build docker-run docker-stop docker-clean swagger migrate-up migrate-down help

# Цель по умолчанию
all: clean deps fmt vet test build

## Сборка
build: ## Сборка приложения
	@echo "$(GREEN)Сборка приложения...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) -v -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/main.go
	@echo "$(GREEN)✓ Приложение собрано в $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

clean: ## Очистка собранных файлов
	@echo "$(YELLOW)Очистка...$(NC)"
	@$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -rf $(DOCS_DIR)
	@echo "$(GREEN)✓ Очистка завершена$(NC)"

## Тестирование
test: ## Запуск тестов
	@echo "$(BLUE)Запуск тестов...$(NC)"
	@$(GOTEST) -v ./...

test-coverage: ## Запуск тестов с покрытием
	@echo "$(BLUE)Запуск тестов с покрытием...$(NC)"
	@$(GOTEST) -v -coverprofile=coverage.out ./...
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Отчет о покрытии сохранен в coverage.html$(NC)"

## Разработка
deps: ## Загрузка зависимостей
	@echo "$(BLUE)Загрузка зависимостей...$(NC)"
	@$(GOMOD) download
	@$(GOMOD) tidy
	@echo "$(GREEN)✓ Зависимости загружены$(NC)"

fmt: ## Форматирование кода
	@echo "$(BLUE)Форматирование кода...$(NC)"
	@$(GOFMT) ./...
	@echo "$(GREEN)✓ Код отформатирован$(NC)"

vet: ## Статический анализ кода
	@echo "$(BLUE)Статический анализ...$(NC)"
	@$(GOCMD) vet ./...
	@echo "$(GREEN)✓ Анализ завершен$(NC)"

lint: ## Линтер (требует golangci-lint)
	@echo "$(BLUE)Запуск линтера...$(NC)"
	@golangci-lint run
	@echo "$(GREEN)✓ Линтер завершен$(NC)"

run: ## Запуск приложения в режиме разработки
	@echo "$(GREEN)Запуск приложения в режиме разработки...$(NC)"
	@$(GOCMD) run ./cmd/main.go

dev: deps fmt swagger ## Подготовка к разработке
	@echo "$(GREEN)✓ Окружение для разработки готово$(NC)"
	@echo "$(YELLOW)Для запуска используйте: make run$(NC)"

## Docker
docker-build: ## Сборка Docker образа
	@echo "$(BLUE)Сборка Docker образа...$(NC)"
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "$(GREEN)✓ Docker образ собран$(NC)"

docker-run: ## Запуск через Docker Compose
	@echo "$(GREEN)Запуск сервисов через Docker Compose...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)✓ Сервисы запущены$(NC)"
	@echo "$(YELLOW)Swagger UI: http://localhost:8080/swagger/index.html$(NC)"
	@echo "$(YELLOW)API: http://localhost:8080/api/v1$(NC)"

docker-stop: ## Остановка Docker Compose
	@echo "$(YELLOW)Остановка сервисов...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✓ Сервисы остановлены$(NC)"

docker-clean: ## Очистка Docker ресурсов
	@echo "$(YELLOW)Очистка Docker ресурсов...$(NC)"
	@docker-compose down -v --rmi all --remove-orphans
	@echo "$(GREEN)✓ Docker ресурсы очищены$(NC)"

docker-logs: ## Просмотр логов Docker Compose
	@docker-compose logs -f

## Swagger
swagger: ## Генерация Swagger документации
	@echo "$(BLUE)Генерация Swagger документации...$(NC)"
	@which swag > /dev/null || (echo "$(RED)swag не установлен. Установите: go install github.com/swaggo/swag/cmd/swag@latest$(NC)" && exit 1)
	@swag init -g cmd/main.go
	@echo "$(GREEN)✓ Swagger документация сгенерирована в ./docs$(NC)"

swagger-install: ## Установка Swagger CLI
	@echo "$(BLUE)Установка swag CLI...$(NC)"
	@$(GOCMD) install github.com/swaggo/swag/cmd/swag@latest
	@echo "$(GREEN)✓ swag установлен$(NC)"

## База данных
db-up: ## Запуск только PostgreSQL
	@echo "$(GREEN)Запуск PostgreSQL...$(NC)"
	@docker-compose up -d postgres
	@echo "$(GREEN)✓ PostgreSQL запущен$(NC)"

db-down: ## Остановка PostgreSQL
	@echo "$(YELLOW)Остановка PostgreSQL...$(NC)"
	@docker-compose stop postgres
	@echo "$(GREEN)✓ PostgreSQL остановлен$(NC)"

db-shell: ## Подключение к PostgreSQL shell
	@echo "$(BLUE)Подключение к PostgreSQL...$(NC)"
	@docker-compose exec postgres psql -U subscription_user -d subscription_db

migrate-install: ## Установка migrate CLI
	@echo "$(BLUE)Установка migrate CLI...$(NC)"
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "$(GREEN)✓ migrate установлен$(NC)"

## Утилиты
check-ports: ## Проверка занятых портов
	@echo "$(BLUE)Проверка портов 8080 и 5432...$(NC)"
	@lsof -i :8080 || echo "Порт 8080 свободен"
	@lsof -i :5432 || echo "Порт 5432 свободен"

health: ## Проверка здоровья сервиса
	@echo "$(BLUE)Проверка здоровья сервиса...$(NC)"
	@curl -f http://localhost:8080/health || echo "$(RED)Сервис недоступен$(NC)"

api-test: ## Простой тест API
	@echo "$(BLUE)Тестирование API...$(NC)"
	@echo "Health check:"
	@curl -s http://localhost:8080/health | jq .
	@echo ""
	@echo "Swagger доступен по адресу: http://localhost:8080/swagger/index.html"

## Полезные цели для CI/CD
ci: deps fmt vet test ## CI пайплайн
	@echo "$(GREEN)✓ CI пайплайн успешно завершен$(NC)"

release: clean deps fmt vet test build docker-build ## Подготовка релиза
	@echo "$(GREEN)✓ Релиз готов$(NC)"

## Справка
help: ## Показать эту справку
	@echo "$(BLUE)Доступные команды:$(NC)"
	@egrep -h '\s##\s' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""
	@echo "$(YELLOW)Примеры использования:$(NC)"
	@echo "  make dev          # Подготовка окружения для разработки"
	@echo "  make run          # Запуск приложения локально"
	@echo "  make docker-run   # Запуск через Docker Compose"
	@echo "  make test         # Запуск тестов"
	@echo "  make swagger      # Генерация Swagger документации"
	@echo "  make help         # Показать справку"

# Скрытая цель для отображения информации о проекте
info:
	@echo "$(BLUE)Subscription Service$(NC)"
	@echo "$(YELLOW)Версия Go:$(NC) $(shell go version)"
	@echo "$(YELLOW)Имя приложения:$(NC) $(APP_NAME)"
	@echo "$(YELLOW)Docker образ:$(NC) $(DOCKER_IMAGE):$(DOCKER_TAG)"
