package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/controllers"
)

func SetupUnProtectedRoutes(router *gin.Engine) {
	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, Updated!")
	})

	router.GET("/movies", controller.GetMovies())

	// Auth Routes
	router.POST("/auth/register", controller.RegisterUser())
	router.POST("/auth/login", controller.UserLogin())
}
