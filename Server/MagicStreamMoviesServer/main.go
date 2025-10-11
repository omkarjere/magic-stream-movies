package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/database"
	"github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/routes"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	// This is the main function
	router := gin.Default()

	var client *mongo.Client = database.Connect()

	routes.SetupUnProtectedRoutes(router, client)
	routes.SetupProtectedRoutes(router, client)

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server, ", err)
	}
}
