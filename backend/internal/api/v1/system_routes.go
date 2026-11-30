package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/ataffe/SugarKubed/backend/internal/system"
)

func registerSystemRoutes(router *gin.Engine) {

	system_handler := system.NewSystemHandler()
	v1 := router.Group("/api/v1")
	{
		v1.GET("/healthz", system_handler.HealthCheck)
	}
}
