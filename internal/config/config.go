package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	AppEnv             string
	AppPort            string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPass             string
	DBName             string
	LogLevel           string
	LogPath            string
	CORSAllowedOrigins string
}

type ConfigUserService struct {
	DBURLUserService string
	UserServiceURL   string
}

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: no .env file found, using environment variables")
	}

	return &Config{
		AppEnv:             viper.GetString("APP_ENV"),
		AppPort:            viper.GetString("APP_PORT"),
		DBHost:             viper.GetString("DB_HOST"),
		DBPort:             viper.GetString("DB_PORT"),
		DBUser:             viper.GetString("DB_USER"),
		DBPass:             viper.GetString("DB_PASS"),
		DBName:             viper.GetString("DB_NAME"),
		LogLevel:           viper.GetString("LOG_LEVEL"),
		LogPath:            viper.GetString("LOG_PATH"),
		CORSAllowedOrigins: viper.GetString("CORS_ALLOWED_ORIGINS"),
	}
}
