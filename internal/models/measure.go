package models

type Measure struct {
	ID   int    `'json:"id"`
	Name string `'json:"name"`
}

type MeasureRequest struct {
	Name string `'json:"name"`
}
