package cmd

import (
	"ecommerce/config"
	"ecommerce/infra/db"
	"ecommerce/product"
	"ecommerce/repo"
	"ecommerce/rest"
	productHandler "ecommerce/rest/handlers/product"
	reviewHandler "ecommerce/rest/handlers/review"
	userHandler "ecommerce/rest/handlers/user"
	"ecommerce/rest/middlewares"
	"ecommerce/user"
	"log"
	"os"
)

func Serve() {
	cnf := config.GetConfig() // Load configuration

	dbConn, err := db.NewDBConnection(cnf.DB) // Establish database connection
	if err != nil {
		log.Fatalf("Failed to establish database connection: %v", err)
		os.Exit(1)
	}

	err = db.MigrateDB(dbConn, "./migrations")
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
		os.Exit(1)
	}

	// Initialize repositories
	userRepo := repo.NewUserRepository(dbConn)
	productRepo := repo.NewProductRepository(dbConn)
	//reviewRepo := review.NewHandler()

	//Initialize domain services
	userService := user.NewService(userRepo)
	productService := product.NewService(productRepo)

	middlewares := middlewares.NewMiddlewares(cnf) // Initialize middlewares with the loaded configuration

	// Initialize handlers with the loaded configuration and repositories
	userHandler := userHandler.NewHandler(cnf, userService)
	productHandler := productHandler.NewHandler(middlewares, productService)
	reviewHandler := reviewHandler.NewHandler(middlewares)

	// Create a new server instance
	server := rest.NewServer(cnf,
		productHandler,
		userHandler,
		reviewHandler,
	)

	server.StartServer() // Start the server with the loaded configuration
}
