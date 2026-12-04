package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var configurations *Config

type Config struct {
	Version      string
	ServiceName  string
	HttpPort     int
	JWTSecretKey string
}

func loadConfig() {
	godotenv.Load()
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading .env file", err)
		os.Exit(1)
	}

	version := os.Getenv("VERSION")
	if version == "" {
		log.Println("Version is required")
		os.Exit(1)
	}

	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		log.Println("Service name is required")
		os.Exit(1)
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		log.Println("HTTP port is required")
		os.Exit(1)
	}

	httpPortInt, err := strconv.ParseInt(httpPort, 10, 64)
	if err != nil {
		log.Println("Invalid HTTP port")
		os.Exit(1)
	}

	jwtSecretKey := os.Getenv("JWT_SECRET_KEY")
	if jwtSecretKey == "" {
		log.Println("JWT secret key is required")
		os.Exit(1)
	}

	configurations = &Config{
		Version:      version,
		ServiceName:  serviceName,
		HttpPort:     int(httpPortInt),
		JWTSecretKey: jwtSecretKey,
	}

}

func GetConfig() *Config { // Singleton Design Pattern
	if configurations == nil {
		loadConfig()
	}
	return configurations
}
