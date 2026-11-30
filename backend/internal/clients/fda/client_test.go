package fda

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleResponse = `{
	"currentPage": 1,
	"totalPages": 3,
	"foods": [
		{
			"fdcId": 123,
			"description": "COOKIE",
			"dataType": "Branded",
			"publishedDate": "2024-01-01",
			"brandOwner": "Acme",
			"brandName": "Acme Cookies",
			"servingSize": 30,
			"servingSizeUnit": "g",
			"foodNutrients": [
				{"nutrientId": 2000, "nutrientName": "Total Sugars", "nutrientNumber": "269", "value": 9}
			]
		}
	]
}`

func TestSearchFoodData_Success(t *testing.T) {
	var gotQuery, gotKey, gotMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotQuery = r.URL.Query().Get("query")
		gotKey = r.URL.Query().Get("api_key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleResponse))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key")
	resp, err := client.SearchFoodData(context.Background(), "cookie", 10)

	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "cookie", gotQuery)
	assert.Equal(t, "test-key", gotKey)

	assert.Equal(t, 1, resp.CurrentPage)
	assert.Equal(t, 3, resp.TotalPages)
	require.Len(t, resp.Foods, 1)

	food := resp.Foods[0]
	assert.Equal(t, 123, food.FdcId)
	assert.Equal(t, "COOKIE", food.Description)
	assert.Equal(t, "Branded", food.DataType)
	assert.Equal(t, "Acme", food.BrandOwner)
	assert.Equal(t, 30.0, food.ServingSize)
	assert.Equal(t, "g", food.ServingSizeUnit)
	require.Len(t, food.FoodNutrients, 1)
	assert.Equal(t, 2000, food.FoodNutrients[0].NutrientId)
	assert.Equal(t, 9.0, food.FoodNutrients[0].Value)
}

func TestSearchFoodData_QueryWithSpecialCharacters(t *testing.T) {
	var gotQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query().Get("query")
		_, _ = w.Write([]byte(`{"foods": []}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "key")
	query := "mac & cheese"
	_, err := client.SearchFoodData(context.Background(), query, 10)

	require.NoError(t, err)
	assert.Equal(t, query, gotQuery)
}

func TestSearchFoodData_BadRequestReturnsEmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	client := NewClient(server.URL, "key")
	resp, err := client.SearchFoodData(context.Background(), "x", 10)

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Empty(t, resp.Foods)
}

func TestSearchFoodData_NonOKStatusReturnsError(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte("upstream failure"))
			}))
			defer server.Close()

			client := NewClient(server.URL, "key")
			resp, err := client.SearchFoodData(context.Background(), "x", 10)

			assert.Nil(t, resp)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "upstream failure")
		})
	}
}

func TestSearchFoodData_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer server.Close()

	client := NewClient(server.URL, "key")
	resp, err := client.SearchFoodData(context.Background(), "x", 10)

	assert.Nil(t, resp)
	assert.Error(t, err)
}

func TestSearchFoodData_ConnectionError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close() // nothing is listening anymore

	client := NewClient(url, "key")
	resp, err := client.SearchFoodData(context.Background(), "x", 10)

	assert.Nil(t, resp)
	assert.Error(t, err)
}

func TestSearchFoodData_InvalidBaseURL(t *testing.T) {
	client := NewClient("http://bad host\x7f", "key")
	resp, err := client.SearchFoodData(context.Background(), "x", 10)

	assert.Nil(t, resp)
	assert.Error(t, err)
}

func TestSearchFoodData_CanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"foods": []}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := NewClient(server.URL, "key")
	resp, err := client.SearchFoodData(ctx, "x", 10)

	assert.Nil(t, resp)
	assert.ErrorIs(t, err, context.Canceled)
}
