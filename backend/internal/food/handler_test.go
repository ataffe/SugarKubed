package food

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/ataffe/SugarKubed/backend/internal/clients/fda"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const upstreamBody = `{
	"foods": [{
		"description": "COOKIE",
		"dataType": "Branded",
		"brandOwner": "Acme",
		"servingSize": 50,
		"servingSizeUnit": "g",
		"foodNutrients": [{"nutrientId": 2000, "value": 10}]
	}]
}`

// setupHandler returns a router wired to a fake FDC upstream. The returned
// counter reports how many requests reached the upstream.
func setupHandler(t *testing.T, upstreamStatus int, upstreamBody string) (*gin.Engine, *int) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	hits := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(upstreamStatus)
		_, _ = w.Write([]byte(upstreamBody))
	}))
	t.Cleanup(upstream.Close)

	handler := NewFoodHandler(NewFoodService(fda.NewClient(upstream.URL, "key")))
	router := gin.New()
	router.GET("/api/v1/foods/search", handler.Search)
	return router, &hits
}

func doSearch(router *gin.Engine, params url.Values) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/foods/search?"+params.Encode(), nil)
	router.ServeHTTP(w, req)
	return w
}

func TestFoodHandler_Search_Success(t *testing.T) {
	router, _ := setupHandler(t, http.StatusOK, upstreamBody)

	w := doSearch(router, url.Values{"query": {"cookie"}})

	require.Equal(t, http.StatusOK, w.Code)

	var body FoodSearchResults
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Foods, 1)
	assert.Equal(t, "COOKIE", body.Foods[0].Description)
	assert.Equal(t, 20.0, body.Foods[0].SugarPer100g)
}

func TestFoodHandler_Search_ResponseJSONShape(t *testing.T) {
	router, _ := setupHandler(t, http.StatusOK, upstreamBody)

	w := doSearch(router, url.Values{"query": {"cookie"}})

	var raw map[string][]map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &raw))
	require.Len(t, raw["foods"], 1)
	for _, key := range []string{"description", "brandOwner", "dataType", "sugarPer100g", "servingSize", "servingSizeUnit"} {
		assert.Contains(t, raw["foods"][0], key)
	}
}

func TestFoodHandler_Search_MissingOrBlankQuery(t *testing.T) {
	tests := []struct {
		name   string
		params url.Values
	}{
		{"missing query", url.Values{}},
		{"empty query", url.Values{"query": {""}}},
		{"whitespace only query", url.Values{"query": {"   "}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, hits := setupHandler(t, http.StatusOK, upstreamBody)

			w := doSearch(router, tt.params)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			var body map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, "BAD_REQUEST", body["code"])
			assert.Equal(t, "Invalid request.", body["message"])
			assert.Zero(t, *hits, "upstream should not be called for an invalid request")
		})
	}
}

func TestFoodHandler_Search_PageSizeParsing(t *testing.T) {
	// Invalid or non-positive page sizes must not fail the request.
	for _, pageSize := range []string{"10", "abc", "0", "-3", ""} {
		t.Run("pageSize="+pageSize, func(t *testing.T) {
			router, _ := setupHandler(t, http.StatusOK, upstreamBody)

			w := doSearch(router, url.Values{"query": {"cookie"}, "pageSize": {pageSize}})

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func TestFoodHandler_Search_UpstreamFailureReturns500(t *testing.T) {
	router, _ := setupHandler(t, http.StatusBadGateway, "bad gateway")

	w := doSearch(router, url.Values{"query": {"cookie"}})

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var body map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "INTERNAL_SERVICE_ERROR", body["code"])
	assert.NotContains(t, w.Body.String(), "bad gateway", "upstream details must not leak to the caller")
}

func TestFoodHandler_Search_UpstreamBadRequestReturnsEmptyResults(t *testing.T) {
	router, _ := setupHandler(t, http.StatusBadRequest, "")

	w := doSearch(router, url.Values{"query": {"cookie"}})

	assert.Equal(t, http.StatusOK, w.Code)
	var body FoodSearchResults
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Empty(t, body.Foods)
}
