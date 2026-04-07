package main

import (
	"backend-initial-scafolding/config"
	"backend-initial-scafolding/internal/domain/usecase"
	"backend-initial-scafolding/internal/infrastructure/delivery/handlers"
	"backend-initial-scafolding/internal/infrastructure/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	cfg := config.Load()
	database := repository.NewDatabase(cfg)
	moviesRepository := repository.NewMoviesRepository(database)

	getMoviesUseCase := usecase.NewGetMoviesUseCase(moviesRepository)
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	v1 := router.Group("/api/v1")
	{
		v1.GET("/movies", handlers.GetMoviesHandler(getMoviesUseCase))
	}

	router.Run()
}
