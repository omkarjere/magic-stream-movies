package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/controllers"
	"github.com/omkarjere/magic-stream-movies/Server/MagicStreamMoviesServer/middleware"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SetupProtectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movies/:imdb_id", controller.GetMovie(client))
	router.GET("/movies/recommended", controller.GetRecommendedMovies(client))
	router.POST("/movies", controller.AddMovie(client))
	router.PATCH("/movies/:imdb_id", controller.AdminReviewUpdate(client))
}
