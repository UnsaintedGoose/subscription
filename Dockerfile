# Используем официальный образ Go версии 1.24
FROM golang:1.24-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Устанавливаем необходимые пакеты для сборки
RUN apk add --no-cache git ca-certificates tzdata

# Копируем go mod и sum файлы
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Генерируем swagger документацию
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN swag init -g cmd/main.go

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o subscription ./cmd/main.go

# Финальный образ
FROM alpine:latest

# Устанавливаем необходимые пакеты
RUN apk --no-cache add ca-certificates tzdata

# Создаем пользователя для безопасности
RUN adduser -D -s /bin/sh subscription

# Устанавливаем рабочую директорию
WORKDIR /home/subscription

# Копируем исполняемый файл из builder stage
COPY --from=builder /app/subscription .

# Копируем конфигурационный файл
COPY --from=builder /app/configs ./configs

# Копируем документацию swagger
COPY --from=builder /app/docs ./docs

# Меняем владельца файлов
RUN chown -R subscription:subscription /home/subscription

# Переключаемся на пользователя subscription
USER subscription

# Открываем порт
EXPOSE 8080

# Команда для запуска приложения
CMD ["./subscription"]
