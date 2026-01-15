package api

import (
	"github.com/gin-gonic/gin"
)

func SetupAPI() *gin.Engine {
	r := gin.Default()

	apiHandler := NewAPI()

	apiHandler.BindRoutes(r)

	return r
}
