package handlers

import (
	"backend-initial-scafolding/internal/domain/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetMoviesHandler(GetMoviesUseCase usecase.GetMoviesUseCase) func(ctx *gin.Context) {
	return func(ctx *gin.Context) {
		movies, err := GetMoviesUseCase.Exec()
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"movies": movies})
		return
	}
}
