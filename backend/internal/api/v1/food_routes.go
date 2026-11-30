package v1

import (
	"github.com/ataffe/SugarKubed/backend/config"
	"github.com/ataffe/SugarKubed/backend/internal/clients/fda"
	"github.com/ataffe/SugarKubed/backend/internal/food"
	"github.com/gin-gonic/gin"
)

func registerFoodRoutes(router *gin.Engine, cfg *config.Config) {
	fdaClient := fda.NewClient(cfg.FDC_BASE_URL, cfg.API_KEY)
	foodSearchService := food.NewFoodService(fdaClient)
	foodSearchHandler := food.NewFoodHandler(foodSearchService)

	v1 := router.Group("/api/v1/foods")
	{
		v1.GET("/search", foodSearchHandler.Search)
	}
}
