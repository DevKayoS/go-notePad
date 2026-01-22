package api

import (
	"github.com/DevKayoS/go-notePad/internal/controllers"
	"github.com/DevKayoS/go-notePad/internal/services"
	"github.com/DevKayoS/go-notePad/internal/store/pgstore/database"
	"github.com/gin-gonic/gin"
)

func SetupAPI() *gin.Engine {
	r := gin.Default()

	noteService := services.NewNoteService(database.Pool)
	noteController := controllers.NewNoteController(noteService)

	apiHandler := NewAPI(noteController)

	apiHandler.BindRoutes(r)

	return r
}
