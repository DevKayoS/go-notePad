package api

import (
	"net/http"

	"github.com/DevKayoS/go-notePad/internal/controllers"
	middleware "github.com/DevKayoS/go-notePad/internal/middlewares"
	"github.com/DevKayoS/go-notePad/internal/routes"
	"github.com/gin-gonic/gin"
)

type API struct {
	noteController *controllers.NoteController
}

func NewAPI(nc *controllers.NoteController) *API {
	return &API{nc}
}

func (a *API) BindRoutes(r *gin.Engine) {
	r.Use(middleware.ErrorHandler())

	api := r.Group("/api/v1")

	apiPublic := api.Group("/")
	{
		apiPublic.GET("/health", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"message": "ok",
			})
		})

		routes.SetupNoteRoutes(apiPublic, a.noteController)
	}
}
