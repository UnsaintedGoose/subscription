package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/subscription/pkg/handler"
	"github.com/subscription/pkg/repository"
	"github.com/subscription/pkg/service"
	"github.com/subscription/configs"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

)


func main() {
	// Загружаем конфигурацию
	cfg := configs.GetConfig()

	// Подключение к базе данных PostgreSQL
	db, err := sqlx.Connect("postgres", cfg.Database.ConnectionString())
	if err != nil {
		log.Fatalf("Ошибка подключения к базе данных: %v", err)
	}
	defer db.Close()

	log.Println("Успешное подключение к базе данных PostgreSQL")

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		log.Fatalf("Ошибка ping базы данных: %v", err)
	}

	// Инициализация слоев архитектуры
	repos := repository.NewRepository(db)
	services := service.NewService(repos)
	handlers := handler.NewHandler(services)

	// Настройка Gin роутера
	router := gin.New()

	// Middleware для логирования
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Swagger документация
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Регистрация маршрутов API
	handlers.InitRoutes(router)

	// Запуск сервера
	log.Printf("Запуск сервера на порту %s", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
