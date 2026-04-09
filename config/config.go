package config

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {

	godotenv.Load()
}

func GetEnv(key, fallback string) string {
	LoadEnv()
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
