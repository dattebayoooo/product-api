package routers

import (
	"product-api/internal/handlers"

	"github.com/gorilla/mux"
)

func NewRouter() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/measure/", handlers.GetMeasures).Methods("GET")
	r.HandleFunc("/measure/{id}", handlers.GetMeasure).Methods("GET")
	r.HandleFunc("/measure/", handlers.CreateMeasure).Methods("POST")
	r.HandleFunc("/measure/{id}", handlers.UpdateMeasure).Methods("PUT")
	r.HandleFunc("/measure/{id}", handlers.DeleteMeasure).Methods("DELETE")

	r.HandleFunc("/product/", handlers.GetProducts).Methods("GET")
	r.HandleFunc("/product/{id}", handlers.GetProduct).Methods("GET")
	r.HandleFunc("/product/", handlers.CreateProduct).Methods("POST")
	r.HandleFunc("/product/{id}", handlers.UpdateProduct).Methods("PUT")
	r.HandleFunc("/product/{id}", handlers.DeleteProduct).Methods("DELETE")

	return r
}
