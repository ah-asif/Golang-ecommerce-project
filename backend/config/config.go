package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var configurations *Config

type DBConfig struct {
	Host      string
	Port      int
	Name      string
	User      string
	Password  string
	EnableSSL bool
}

type Config struct {
	Version      string
	ServiceName  string
	HttpPort     int
	JWTSecretKey string
	DB           *DBConfig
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

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		log.Println("DB host is required")
		os.Exit(1)
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		log.Println("DB port is required")
		os.Exit(1)
	}

	dbPortInt, err := strconv.ParseInt(dbPort, 10, 64)
	if err != nil {
		log.Println("Invalid DB port")
		os.Exit(1)
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		log.Println("DB name is required")
		os.Exit(1)
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		log.Println("DB user is required")
		os.Exit(1)
	}

	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		log.Println("DB password is required")
		os.Exit(1)
	}

	enableSSL := os.Getenv("DB_ENABLE_SSL")
	if enableSSL == "" {
		log.Println("DB enable SSL is required")
		os.Exit(1)
	}

	enableSSLBool, err := strconv.ParseBool(enableSSL)
	if err != nil {
		log.Println("Invalid DB enable SSL value")
		os.Exit(1)
	}

	dbConfig := &DBConfig{

		Host:      dbHost,
		Port:      int(dbPortInt),
		Name:      dbName,
		User:      dbUser,
		Password:  dbPassword,
		EnableSSL: enableSSLBool,
	}

	configurations = &Config{
		Version:      version,
		ServiceName:  serviceName,
		HttpPort:     int(httpPortInt),
		JWTSecretKey: jwtSecretKey,
		DB:           dbConfig,
	}

}

func GetConfig() *Config { // Singleton Design Pattern
	if configurations == nil {
		loadConfig()
	}
	return configurations
}
