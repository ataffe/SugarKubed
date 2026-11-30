package food

type FoodSearchResults struct {
	Foods []FoodItem `json:"foods"`
}

type FoodItem struct {
	Description     string  `json:"description"`
	BrandOwner      string  `json:"brandOwner"`
	DataType        string  `json:"dataType"`
	SugarPer100g    float64 `json:"sugarPer100g"`
	ServingSize     float64 `json:"servingSize"`
	ServingSizeUnit string  `json:"servingSizeUnit"`
}
