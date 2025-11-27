package main

import (
	"fmt"

	"github.com/OlamidotunIY/MagicStreamMovies/Server/MagicStreamMoviesServer/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	routes.SetupPublicRoutes(router)
	routes.SetupProtectedRoutes(router)

	// Start the server on port 8080
	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
