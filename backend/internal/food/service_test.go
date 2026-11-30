package food

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ataffe/SugarKubed/backend/internal/clients/fda"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newServiceWithUpstream(t *testing.T, status int, body string) *FoodService {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return NewFoodService(fda.NewClient(server.URL, "key"))
}

func TestFoodService_SearchFoodData_MapsFields(t *testing.T) {
	service := newServiceWithUpstream(t, http.StatusOK, `{
		"foods": [{
			"fdcId": 1,
			"description": "COOKIE",
			"dataType": "Branded",
			"brandOwner": "Acme",
			"servingSize": 50,
			"servingSizeUnit": "g",
			"foodNutrients": [{"nutrientId": 2000, "value": 10}]
		}]
	}`)

	results, err := service.SearchFoodData(context.Background(), "cookie", 10)

	require.NoError(t, err)
	require.Len(t, results.Foods, 1)
	assert.Equal(t, FoodItem{
		Description:     "COOKIE",
		BrandOwner:      "Acme",
		DataType:        "Branded",
		SugarPer100g:    20,
		ServingSize:     50,
		ServingSizeUnit: "g",
	}, results.Foods[0])
}

func TestFoodService_SearchFoodData_SkipsFoodsWithInvalidServingSize(t *testing.T) {
	service := newServiceWithUpstream(t, http.StatusOK, `{
		"foods": [
			{"description": "GOOD", "servingSize": 100, "foodNutrients": [{"nutrientId": 2000, "value": 5}]},
			{"description": "NO SERVING SIZE", "foodNutrients": [{"nutrientId": 2000, "value": 5}]},
			{"description": "ALSO GOOD", "servingSize": 100}
		]
	}`)

	results, err := service.SearchFoodData(context.Background(), "x", 10)

	require.NoError(t, err)
	require.Len(t, results.Foods, 2)
	assert.Equal(t, "GOOD", results.Foods[0].Description)
	assert.Equal(t, 5.0, results.Foods[0].SugarPer100g)
	assert.Equal(t, "ALSO GOOD", results.Foods[1].Description)
	assert.Equal(t, 0.0, results.Foods[1].SugarPer100g)
}

func TestFoodService_SearchFoodData_NoResults(t *testing.T) {
	service := newServiceWithUpstream(t, http.StatusOK, `{"foods": []}`)

	results, err := service.SearchFoodData(context.Background(), "nothing", 10)

	require.NoError(t, err)
	require.NotNil(t, results)
	assert.Empty(t, results.Foods)
}

func TestFoodService_SearchFoodData_UpstreamError(t *testing.T) {
	service := newServiceWithUpstream(t, http.StatusInternalServerError, "boom")

	results, err := service.SearchFoodData(context.Background(), "x", 10)

	assert.Nil(t, results)
	assert.Error(t, err)
}
