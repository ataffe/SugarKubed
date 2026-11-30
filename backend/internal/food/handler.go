package food

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	api "github.com/ataffe/SugarKubed/backend/internal/api"
	"github.com/gin-gonic/gin"
)

type FoodHandler struct {
	foodSearchService *FoodService
}

func NewFoodHandler(searchService *FoodService) *FoodHandler {
	return &FoodHandler{
		foodSearchService: searchService,
	}
}

func (h *FoodHandler) Search(ctx *gin.Context) {
	query := strings.TrimSpace(ctx.Query("query"))
	if query == "" {
		slog.Warn("Empty query received.")
		ctx.JSON(http.StatusBadRequest, api.ErrBadRequest)
		return
	}

	pageSize := 50
	if pageSizeStr := ctx.Query("pageSize"); pageSizeStr != "" {
		parsed, err := strconv.Atoi(pageSizeStr)
		if err != nil {
			slog.Warn("Error parsing page size from query, defaulting to 50", "pageSize", pageSizeStr, "error", err)
		} else if parsed > 0 {
			pageSize = parsed
		}
	}

	foodSearchResults, err := h.foodSearchService.SearchFoodData(ctx.Request.Context(), query, pageSize)
	if err != nil {
		slog.Error("Failed to search for food data", "query", query, "error", err)
		ctx.JSON(http.StatusInternalServerError, api.ErrInternalServiceError)
		return
	}

	ctx.JSON(http.StatusOK, foodSearchResults)
}
