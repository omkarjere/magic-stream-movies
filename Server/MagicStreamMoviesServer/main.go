package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/routes"
)

func main() {
	// This is the main function
	router := gin.Default()

	routes.SetupUnProtectedRoutes(router)
	routes.SetupProtectedRoutes(router)

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server, ", err)
	}
}
