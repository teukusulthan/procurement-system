package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("env file not found")
	}
}

func DBDSN() string {
	return os.Getenv("DATABASE_DSN")
}

func JWTSecret() string {
	return os.Getenv("JWT_SECRET")
}
