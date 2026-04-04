package config

import (
	"estacionamiento-backend/internal/log"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                 string
	UDPPort                string
	HttpPort               string
	DBUsername             string
	DBPassword             string
	DBHost                 string
	DBPort                 string
	DBName                 string
	RabbitMQURL            string
	RabbitMQStatusExchange string
	RabbitMQStatusRouteKey string
}

func (cfg *Config) GetDBAddr() string {
	return fmt.Sprintf("%s:%s@%s:%s/%s", cfg.DBUsername, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
}

var (
	config *Config
	once   sync.Once
)

func LoadConfig() *Config {
	once.Do(func() {
		envFlag := flag.String("env", "", "Application environment (e.g. production, development)")
		flag.Parse()
		env := *envFlag
		if env == "" {
			env = getEnv("APP_ENV", "development")
		}
		env = strings.ToLower(env)
		if env == "development" || env == "dev" {
			if err := godotenv.Load(); err != nil {
				log.Logger.Error("Error loading .env file")
			}
		}
		config = &Config{
			AppEnv:                 env,
			UDPPort:                getEnv("UDP_PORT", "8765"),
			HttpPort:               getEnv("HTTP_PORT", "5555"),
			DBUsername:             getEnv("DB_USERNAME", "root"),
			DBPassword:             getEnv("DB_PASSWORD", "root"),
			DBHost:                 getEnv("DB_HOST", "localhost"),
			DBPort:                 getEnv("DB_PORT", "5432"),
			DBName:                 getEnv("DB_NAME", "estacionamiento-v2"),
			RabbitMQURL:            getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
			RabbitMQStatusExchange: getEnv("RABBITMQ_SPOT_STATUS_EXCHANGE", "atenea.spot.events"),
			RabbitMQStatusRouteKey: getEnv("RABBITMQ_SPOT_STATUS_ROUTING_KEY", "spot.status.updated"),
		}
		log.Logger.Info("Config loaded")
	})
	return config
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
