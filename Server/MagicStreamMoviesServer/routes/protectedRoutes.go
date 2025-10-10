package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/controllers"
	"github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/middleware"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movies/:imdb_id", controller.GetMovie())
	router.GET("/movies/recommended", controller.GetRecommendedMovies())
	router.POST("/movies", controller.AddMovie())
	router.PATCH("/movies/:imdb_id", controller.AdminReviewUpdate())
}
