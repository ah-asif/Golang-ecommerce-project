package cmd

import (
	"ecommerce/config"
	"ecommerce/rest"
	"ecommerce/rest/handlers/product"
	"ecommerce/rest/handlers/review"
	"ecommerce/rest/handlers/user"
	"ecommerce/rest/middlewares"
)

func Serve() {
	cnf := config.GetConfig() // Load configuration

	middlewares := middlewares.NewMiddlewares(cnf) // Initialize middlewares with the loaded configuration

	productHandler := product.NewHandler(middlewares) // Initialize product handler
	userHandler := user.NewHandler()                  // Initialize user handler
	reviewHandler := review.NewHandler(middlewares)   // Initialize review handler

	// Create a new server instance
	server := rest.NewServer(cnf,
		productHandler,
		userHandler,
		reviewHandler,
	)

	server.StartServer() // Start the server with the loaded configuration
}
