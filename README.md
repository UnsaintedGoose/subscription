# Subscription Service

REST API сервис для агрегации данных об онлайн-подписках пользователей.

## 📋 Описание

Сервис предоставляет HTTP API для управления подписками пользователей с возможностью:

- CRUD операций над записями о подписках
- Подсчета суммарной стоимости подписок за выбранный период
- Фильтрации по ID пользователя и названию подписки
- Автоматической генерации Swagger документации

## 🏗️ Архитектура

Проект построен на принципах **Clean Architecture** и состоит из следующих слоев:

- **Handler** - HTTP обработчики запросов (Gin)
- **Service** - бизнес-логика и валидация
- **Repository** - работа с базой данных (sqlx + PostgreSQL)
- **Models** - модели данных

```
subscription/
├── cmd/main.go           # Точка входа в приложение
├── configs/              # Конфигурация
│   ├── config.yaml       # Файл конфигурации
│   └── config.go         # Загрузчик конфигурации
├── pkg/                  # Основная логика приложения
│   ├── models/           # Модели данных
│   ├── handler/          # HTTP обработчики
│   ├── service/          # Бизнес-логика
│   └── repository/       # Работа с БД
├── schema/               # SQL миграции
├── docs/                 # Swagger документация (генерируется)
├── docker-compose.yml    # Docker Compose конфигурация
├── Dockerfile           # Docker образ
├── Makefile             # Команды для разработки
├── go.mod               # Go модули
└── README.md            # Документация
```

## 🚀 Быстрый старт

### Требования

- Go 1.24+
- Docker & Docker Compose
- Make (опционально)

### Запуск с Docker Compose

1. **Клонируйте репозиторий:**
   ```bash
   git clone <repository-url>
   cd subscription
   ```

2. **Запустите сервисы:**
   ```bash
   make docker-run
   # или
   docker-compose up -d
   ```

3. **Проверьте работу:**
   ```bash
   curl http://localhost:8080/health
   ```

4. **Откройте Swagger UI:**
   http://localhost:8080/swagger/index.html

### Локальная разработка

1. **Подготовьте окружение:**
   ```bash
   make dev
   ```

2. **Запустите PostgreSQL:**
   ```bash
   make db-up
   ```

3. **Запустите приложение:**
   ```bash
   make run
   ```

## 📚 API Документация

### Endpoints

| Метод  | Путь                            | Описание                           |
|--------|--------------------------------|------------------------------------|
| GET    | `/health`                      | Проверка состояния сервиса        |
| POST   | `/api/v1/subscriptions`        | Создание подписки                  |
| GET    | `/api/v1/subscriptions`        | Список подписок (с фильтрацией)    |
| GET    | `/api/v1/subscriptions/{id}`   | Получение подписки по ID           |
| PUT    | `/api/v1/subscriptions/{id}`   | Обновление подписки               |
| DELETE | `/api/v1/subscriptions/{id}`   | Удаление подписки                 |
| GET    | `/api/v1/subscriptions/cost-summary` | Подсчет суммарной стоимости |

### Примеры запросов

#### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

#### Получение всех подписок с фильтрацией

```bash
# Все подписки пользователя
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba"

# Подписки по названию сервиса
curl "http://localhost:8080/api/v1/subscriptions?service_name=Netflix"

# Подписки за период
curl "http://localhost:8080/api/v1/subscriptions?start_period=01-2025&end_period=12-2025"
```

#### Подсчет суммарной стоимости

```bash
# Общая стоимость всех подписок
curl "http://localhost:8080/api/v1/subscriptions/cost-summary"

# Стоимость подписок пользователя за период
curl "http://localhost:8080/api/v1/subscriptions/cost-summary?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&start_period=01-2025&end_period=12-2025"
```

## 🗃️ Модель данных

### Subscription (Подписка)

```json
{
  "id": 1,
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "end_date": null,
  "created_at": "2025-08-11T14:15:22Z",
  "updated_at": "2025-08-11T14:15:22Z"
}
```

### Поля

- `id` - уникальный идентификатор подписки
- `service_name` - название сервиса (строка, макс. 255 символов)
- `price` - стоимость в рублях (целое число > 0)
- `user_id` - UUID пользователя
- `start_date` - дата начала в формате "MM-YYYY"
- `end_date` - дата окончания в формате "MM-YYYY" (опционально)
- `created_at` - время создания записи
- `updated_at` - время последнего обновления

## ⚙️ Конфигурация

### config.yaml

```yaml
server:
  port: "8080"

database:
  host: "postgres"
  port: 5432
  user: "subscription_user"
  password: "subscription_password"
  dbname: "subscription_db"
  sslmode: "disable"

logging:
  level: "info"
  format: "json"
```

### Переменные окружения

- `PORT` - порт сервера (по умолчанию: 8080)
- `DB_HOST` - хост PostgreSQL
- `DB_PORT` - порт PostgreSQL
- `DB_USER` - пользователь БД
- `DB_PASSWORD` - пароль БД
- `DB_NAME` - имя базы данных
- `DB_SSLMODE` - режим SSL
- `LOG_LEVEL` - уровень логирования
- `LOG_FORMAT` - формат логов

## 🛠️ Команды Make

```bash
# Разработка
make dev         # Подготовка окружения для разработки
make run         # Запуск приложения локально
make test        # Запуск тестов
make fmt         # Форматирование кода
make vet         # Статический анализ

# Docker
make docker-run  # Запуск через Docker Compose
make docker-stop # Остановка контейнеров
make docker-clean # Очистка Docker ресурсов

# База данных
make db-up       # Запуск только PostgreSQL
make db-shell    # Подключение к PostgreSQL

# Swagger
make swagger     # Генерация документации

# Сборка
make build       # Сборка приложения
make clean       # Очистка артефактов

# Помощь
make help        # Показать все команды
```

## 🧪 Тестирование

### Запуск тестов

```bash
# Все тесты
make test

# Тесты с покрытием
make test-coverage
```

### Тестовые данные

При запуске создается несколько тестовых записей для демонстрации API:

- Подписки на Yandex Plus, Netflix, Spotify и другие сервисы
- Разные пользователи (UUID)
- Различные периоды действия подписок

## 📋 База данных

### Схема таблицы subscriptions

```sql
CREATE TABLE subscriptions (
    id SERIAL PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    price INTEGER NOT NULL CHECK (price > 0),
    user_id UUID NOT NULL,
    start_date VARCHAR(7) NOT NULL,
    end_date VARCHAR(7),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### Индексы

- `idx_subscriptions_user_id` - по user_id
- `idx_subscriptions_service_name` - по service_name
- `idx_subscriptions_start_date` - по start_date
- `idx_subscriptions_end_date` - по end_date
- `idx_subscriptions_created_at` - по created_at

## 🔧 Разработка

### Структура проекта

Проект следует принципам Clean Architecture:

1. **cmd/main.go** - точка входа, инициализация зависимостей
2. **pkg/models** - модели данных и DTO
3. **pkg/repository** - слой доступа к данным
4. **pkg/service** - бизнес-логика и валидация
5. **pkg/handler** - HTTP обработчики

### Добавление новых функций

1. Создайте модель в `pkg/models`
2. Добавьте методы в репозиторий `pkg/repository`
3. Реализуйте бизнес-логику в `pkg/service`
4. Создайте HTTP обработчики в `pkg/handler`
5. Добавьте маршруты в `InitRoutes`
6. Обновите Swagger комментарии

## 🚨 Валидация

Сервис включает следующие проверки:

- **Название сервиса**: не пустое, до 255 символов
- **Стоимость**: положительное целое число, до 1,000,000 рублей
- **User ID**: валидный UUID
- **Даты**: формат MM-YYYY, разумные значения года
- **Период**: дата окончания позже даты начала

## 📊 Мониторинг

### Health Check

```bash
GET /health
```

Ответ:
```json
{
  "status": "ok",
  "message": "Subscription service is running"
}
```

### Логирование

Все операции логируются в JSON формате:

- Запросы и ответы
- Ошибки базы данных
- Валидационные ошибки
- Системные события

## 🔐 Безопасность

- Использование prepared statements для защиты от SQL инъекций
- Валидация всех входных данных
- Ограничения на размер данных
- Запуск приложения от непривилегированного пользователя в Docker

## 🐳 Docker

### Многоэтапная сборка

Dockerfile использует многоэтапную сборку для оптимизации:

1. **builder** - сборка Go приложения
2. **final** - минимальный Alpine образ с приложением

### Сервисы Docker Compose

- **postgres** - PostgreSQL база данных
- **subscription-service** - основное приложение
- **nginx** - reverse proxy (опционально)

## 📝 Логи

Примеры логов:

```json
{"level":"info","time":"2025-08-11T14:15:22Z","message":"Успешное подключение к базе данных PostgreSQL"}
{"level":"info","time":"2025-08-11T14:15:22Z","message":"Запуск сервера на порту 8080"}
```

## 🤝 Вклад в проект

1. Форк репозитория
2. Создание feature branch
3. Коммит изменений
4. Push в branch
5. Создание Pull Request

## 📄 Лицензия

MIT License

## 📞 Поддержка

По вопросам обращайтесь к разработчикам проекта.

---

**Subscription Service** - надежное решение для управления подписками пользователей.
