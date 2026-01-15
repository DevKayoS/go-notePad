package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type API struct{}

func NewAPI() *API {
	return &API{}
}

func (a *API) BindRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")

	api.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
		return
	})

	// TODO: implementar as rotas do notepad
}
