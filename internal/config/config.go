package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	Env  string // dev, stage, prod
	DatabaseURL string
}

// any function that must be executed without returning any error must get panicked and 
// thus we name the function with the prefix "Must"
func MustLoad() Config {
	godotenv.Load()

	port := os.Getenv("PORT")

	if port == "" {
		panic("PORT is required")
	}

	env := os.Getenv("ENV")

	if env == "" {
		panic("ENV is required")
	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		panic("Database URL is required")
	}

	return Config{
		Port: port,
		Env:  env,
		DatabaseURL: dbUrl,
	}
}
