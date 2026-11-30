package cmd

import (
	"ecommerce/config"
	"ecommerce/rest"
)

func Serve() {
	cnf := config.GetConfig() // Load configuration

	rest.StartServer(cnf) // Start the server with the loaded configuration
}
