package fda

import (
	"errors"
	"math"
)

type FDAFoodDataSearchResponse struct {
	CurrentPage int    `json:"currentPage"`
	TotalPages  int    `json:"totalPages"`
	Foods       []Food `json:"foods"`
}

type Food struct {
	FdcId           int            `json:"fdcId"`
	Description     string         `json:"description"`
	DataType        string         `json:"dataType"`
	PublishedData   string         `json:"publishedDate"`
	BrandOwner      string         `json:"brandOwner"`
	BrandName       string         `json:"brandName"`
	ServingSize     float64        `json:"servingSize"`
	ServingSizeUnit string         `json:"servingSizeUnit"`
	FoodNutrients   []FoodNutrient `json:"foodNutrients"`
}

func (f *Food) SugarPer100g() (float64, error) {
	if f.ServingSize <= 0 {
		return 0, errors.New("Serving size must be greater than 0.")
	}

	for _, nutrient := range f.FoodNutrients {
		if nutrient.NutrientId == 2000 {
			sugarPer100g := (nutrient.Value / f.ServingSize) * 100
			return math.Round(sugarPer100g*100) / 100, nil
		}
	}

	// Item has no sugar
	return 0, nil
}

type FoodNutrient struct {
	NutrientId     int     `json:"nutrientId"`
	NutrientName   string  `json:"nutrientName"`
	NutrientNumber string  `json:"nutrientNumber"`
	Value          float64 `json:"value"`
}
