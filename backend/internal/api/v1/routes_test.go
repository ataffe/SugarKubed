package v1

import (
	"github.com/ataffe/SugarKubed/backend/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	cfg := config.Config{}
	RegisterRoutes(router, &cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/healthz", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

func TestRegisterRoutes_FoodSearchRouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	RegisterRoutes(router, &config.Config{})

	// A missing query is rejected by the handler (400) rather than 404,
	// which shows the route is registered and wired to the food handler.
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/foods/search", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, 400, w.Code)
}
