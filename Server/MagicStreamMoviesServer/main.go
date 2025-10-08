package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	controller "github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/controllers"
)

func main() {
	// This is the main function

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Updated!")
	})

	router.GET("/movies", controller.GetMovies())
	router.GET("/movies/:imdb_id", controller.GetMovie())
	router.POST("/movies", controller.AddMovie())

	// Auth Routes
	router.POST("/auth/register", controller.RegisterUser())
	router.POST("/auth/login", controller.UserLogin())

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server, ", err)
	}
}
