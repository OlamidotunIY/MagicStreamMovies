package routes

import (
	controller "github.com/OlamidotunIY/MagicStreamMovies/Server/MagicStreamMoviesServer/controllers"
	"github.com/OlamidotunIY/MagicStreamMovies/Server/MagicStreamMoviesServer/middleware"
	"github.com/gin-gonic/gin"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middleware.AuthMiddleware())

	router.GET("/movies/:imdb_id", controller.GetMovie())
	router.POST("/movies/add", controller.AddMovie())
	router.GET("/movies/recommended", controller.GetRecommendedMovies())
	router.PATCH("/updateReview/:imdb_id", controller.AdminReviewUpdate())
}
