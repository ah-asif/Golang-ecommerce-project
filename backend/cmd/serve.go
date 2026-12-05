package cmd

import (
	"ecommerce/config"
	"ecommerce/infra/db"
	"ecommerce/repo"
	"ecommerce/rest"
	"ecommerce/rest/handlers/product"
	"ecommerce/rest/handlers/review"
	"ecommerce/rest/handlers/user"
	"ecommerce/rest/middlewares"
	"log"
)

func Serve() {
	cnf := config.GetConfig() // Load configuration

	dbConn, err := db.NewDBConnection(cnf.DB) // Establish database connection
	if err != nil {
		log.Fatalf("Failed to establish database connection: %v", err)
	}

	userRepo := repo.NewUserRepository(dbConn)       // Initialize user repository
	productRepo := repo.NewProductRepository(dbConn) // Initialize product repository
	//reviewRepo := review.NewHandler() // Initialize review repository

	middlewares := middlewares.NewMiddlewares(cnf) // Initialize middlewares with the loaded configuration

	userHandler := user.NewHandler(cnf, userRepo)                  // Initialize user handler
	productHandler := product.NewHandler(middlewares, productRepo) // Initialize product handler

	// Initialize other handlers as needed
	reviewHandler := review.NewHandler(middlewares) // Initialize review handler

	// Create a new server instance
	server := rest.NewServer(cnf,
		productHandler,
		userHandler,
		reviewHandler,
	)

	server.StartServer() // Start the server with the loaded configuration
}
