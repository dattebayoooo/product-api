package main

import (
	"log"
	"net/http"
	"product-api/internal/database"
	"product-api/internal/handlers"

	"github.com/gorilla/mux"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("db connect failed ", err)
	}
	defer db.Close()

	r := mux.NewRouter()

	r.HandleFunc("/mearuse", handlers.GetMeasures).Methods("GET")
	r.HandleFunc("/mearuse/{id}", handlers.GetMeasure).Methods("GET")
	r.HandleFunc("/measure", handlers.CreateMeasure).Methods("POST")
	r.HandleFunc("/measure/{id}", handlers.UpdateMeasure).Methods("PUT")
	r.HandleFunc("/measure/{id}", handlers.DeleteMeasure).Methods("DELETE")

	r.HandleFunc("/product", handlers.GetProducts).Methods("GET")
	r.HandleFunc("/product/{id}", handlers.GetProduct).Methods("GET")
	r.HandleFunc("/product/", handlers.CreateProduct).Methods("POST")
	r.HandleFunc("/product/{id}", handlers.UpdateProduct).Methods("PUT")
	r.HandleFunc("/product/{id}", handlers.DeleteProduct).Methods("DELETE")

	log.Println("server start on :8080")

	log.Fatal(http.ListenAndServe(":8080", r))

}
