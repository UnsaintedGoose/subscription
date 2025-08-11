package configs

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

// Config структура конфигурации приложения
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Logging  LoggingConfig  `yaml:"logging"`
}

// ServerConfig настройки сервера
type ServerConfig struct {
	Port string `yaml:"port"`
}

// DatabaseConfig настройки базы данных
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

// LoggingConfig настройки логирования
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// ConnectionString возвращает строку подключения к PostgreSQL
func (db *DatabaseConfig) ConnectionString() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		db.Host, db.Port, db.User, db.Password, db.DBName, db.SSLMode)
}

var config *Config

// GetConfig возвращает глобальную конфигурацию
func GetConfig() *Config {
	if config == nil {
		config = loadConfig()
	}
	return config
}

// loadConfig загружает конфигурацию из файла config.yaml
func loadConfig() *Config {
	configFile := "configs/config.yaml"

	// Проверяем существование файла
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		log.Printf("Файл конфигурации %s не найден, используются значения по умолчанию", configFile)
		return getDefaultConfig()
	}

	// Читаем файл конфигурации
	data, err := os.ReadFile(configFile)
	if err != nil {
		log.Printf("Ошибка чтения файла конфигурации: %v, используются значения по умолчанию", err)
		return getDefaultConfig()
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Printf("Ошибка парсинга конфигурации: %v, используются значения по умолчанию", err)
		return getDefaultConfig()
	}

	log.Println("Конфигурация успешно загружена из файла")
	return &cfg
}

// getDefaultConfig возвращает конфигурацию по умолчанию
func getDefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     5432,
			User:     getEnv("DB_USER", "subscription_user"),
			Password: getEnv("DB_PASSWORD", "subscription_password"),
			DBName:   getEnv("DB_NAME", "subscription_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
	}
}

// getEnv возвращает значение переменной окружения или значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
