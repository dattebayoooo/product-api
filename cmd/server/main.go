package main

import (
	"log"
	"net/http"
	"product-api/internal/database"
	"product-api/internal/routers"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatal("db connect failed ", err)
	}
	defer db.Close()

	r := routers.NewRouter()

	log.Println("server start on :8080")

	log.Fatal(http.ListenAndServe(":8080", r))

}
