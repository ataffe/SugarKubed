package v1

import (
	"github.com/ataffe/SugarKubed/backend/config"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, cfg *config.Config) {
	registerSystemRoutes(router)
	registerFoodRoutes(router, cfg)
}
