package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/controllers"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupUnProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Updated!")
	})

	router.GET("/movies", controller.GetMovies(client))

	// Auth Routes
	router.POST("/auth/register", controller.RegisterUser(client))
	router.POST("/auth/login", controller.UserLogin(client))
}
