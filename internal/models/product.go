package models

type Product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	UnitCost float64 `json:"unit_coast"`
	Measure  int     `json:"measure"`
}

type ProductRequest struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	UnitCost float64 `json:"unit_coast"`
	Measure  int     `json:"measure"`
}
