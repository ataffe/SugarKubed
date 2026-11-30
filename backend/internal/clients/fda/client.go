package fda

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

type Client struct {
	baseUrl    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseUrl string, apiKey string) *Client {
	return &Client{
		baseUrl:    baseUrl,
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (c *Client) SearchFoodData(ctx context.Context, query string, pageSize int) (*FDAFoodDataSearchResponse, error) {
	params := url.Values{}
	params.Set("api_key", c.apiKey)
	params.Set("query", query)
	params.Set("pageSize", strconv.Itoa(pageSize))
	
	endpoint := fmt.Sprintf("%s?%s", c.baseUrl, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest {
		return &FDAFoodDataSearchResponse{}, nil
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("FDA API returned status %d (failed to read error body: %w)", resp.StatusCode, err)
		}
		return nil, fmt.Errorf("FDA API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var foodData FDAFoodDataSearchResponse

	if err := json.NewDecoder(resp.Body).Decode(&foodData); err != nil {
		return nil, err
	}

	return &foodData, nil
}
