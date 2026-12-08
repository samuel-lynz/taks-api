package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	MongoURI  string
	MongoDB   string
	JWTSecret string
}

func Load() Config {
	_ = godotenv.Load()
	c := Config{Port: getenv("PORT", "8080"), MongoURI: os.Getenv("MONGODB_URI"), MongoDB: getenv("MONGODB_DB", "taskdb")}
	if c.MongoURI == "" {
		log.Fatal("MONGODB_URI is required")
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is required")
	}
	c.JWTSecret = secret
	return c
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
