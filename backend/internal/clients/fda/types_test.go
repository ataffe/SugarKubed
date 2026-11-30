package fda

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSugarPer100g(t *testing.T) {
	tests := []struct {
		name     string
		food     Food
		expected float64
		wantErr  bool
	}{
		{
			name: "converts sugar per serving to per 100g",
			food: Food{
				ServingSize:   50,
				FoodNutrients: []FoodNutrient{{NutrientId: 2000, Value: 10}},
			},
			expected: 20,
		},
		{
			name: "rounds to two decimal places",
			food: Food{
				ServingSize:   30,
				FoodNutrients: []FoodNutrient{{NutrientId: 2000, Value: 10}},
			},
			expected: 33.33,
		},
		{
			name: "ignores other nutrients",
			food: Food{
				ServingSize: 100,
				FoodNutrients: []FoodNutrient{
					{NutrientId: 1003, Value: 99},
					{NutrientId: 2000, Value: 12.5},
					{NutrientId: 1004, Value: 77},
				},
			},
			expected: 12.5,
		},
		{
			name: "returns zero when there is no sugar nutrient",
			food: Food{
				ServingSize:   100,
				FoodNutrients: []FoodNutrient{{NutrientId: 1003, Value: 5}},
			},
			expected: 0,
		},
		{
			name:     "returns zero when there are no nutrients",
			food:     Food{ServingSize: 100},
			expected: 0,
		},
		{
			name:    "errors when serving size is zero",
			food:    Food{ServingSize: 0, FoodNutrients: []FoodNutrient{{NutrientId: 2000, Value: 10}}},
			wantErr: true,
		},
		{
			name:    "errors when serving size is negative",
			food:    Food{ServingSize: -5, FoodNutrients: []FoodNutrient{{NutrientId: 2000, Value: 10}}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.food.SugarPer100g()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Zero(t, got)
				return
			}
			assert.NoError(t, err)
			assert.InDelta(t, tt.expected, got, 0.0001)
		})
	}
}
