package cmd

import (
	"ecommerce/config"
	"ecommerce/repo"
	"ecommerce/rest"
	"ecommerce/rest/handlers/product"
	"ecommerce/rest/handlers/review"
	"ecommerce/rest/handlers/user"
	"ecommerce/rest/middlewares"
)

func Serve() {
	cnf := config.GetConfig() // Load configuration

	userRepo := repo.NewUserRepository()       // Initialize user repository
	productRepo := repo.NewProductRepository() // Initialize product repository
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
