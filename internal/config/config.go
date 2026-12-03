package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	APIKey      string
}

func Load() *Config {
	// Di lokal baca file .env; di Koyeb (production) file .env tidak ada, jadi kita abaikan error-nya
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan, membaca dari system environment")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5432"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("FATAL: DATABASE_URL wajib diisi di environment")
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("FATAL: API_KEY wajib diisi di environment")
	}

	return &Config{
		Port:        port,
		DatabaseURL: dbURL,
		APIKey:      apiKey,
	}
}