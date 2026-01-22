package routes

import (
	"github.com/DevKayoS/go-notePad/internal/controllers"
	"github.com/gin-gonic/gin"
)

func SetupNoteRoutes(rg *gin.RouterGroup, nc *controllers.NoteController) {
	note := rg.Group("/notes")
	{
		note.POST("/create", nc.Create)
		note.GET("/list", nc.List)
	}
}
