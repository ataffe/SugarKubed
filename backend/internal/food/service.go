package food

import (
	"context"

	"github.com/ataffe/SugarKubed/backend/internal/clients/fda"
)

type FoodService struct {
	fdaClient *fda.Client
}

func NewFoodService(fdaClient *fda.Client) *FoodService {
	return &FoodService{
		fdaClient: fdaClient,
	}
}

func (s *FoodService) SearchFoodData(ctx context.Context, query string, pageSize int) (*FoodSearchResults, error) {
	foodDataResp, err := s.fdaClient.SearchFoodData(ctx, query, pageSize)
	if err != nil {
		return nil, err
	}

	var foodItems []FoodItem
	for _, f := range foodDataResp.Foods {
		sugarPer100g, err := f.SugarPer100g()
		if err == nil {
			foodItems = append(foodItems, FoodItem{
				Description:     f.Description,
				BrandOwner:      f.BrandOwner,
				DataType:        f.DataType,
				SugarPer100g:    sugarPer100g,
				ServingSize:     f.ServingSize,
				ServingSizeUnit: f.ServingSizeUnit,
			})
		}
	}
	return &FoodSearchResults{Foods: foodItems}, nil
}
