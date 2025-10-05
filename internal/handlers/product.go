package handlers

import (
	"encoding/json"
	"net/http"
	"product-api/internal/database"
	"product-api/internal/models"
	"strconv"

	"github.com/gorilla/mux"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, name, quantity, unit_coast, measure FROM products ORDER BY id")
	if err != nil {
		http.Error(w, "Failed query products: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Quantity, &p.UnitCost, &p.Measure); err != nil {
			http.Error(w, "Failed scan product: "+err.Error(), http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func GetProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var product models.Product

	err = db.QueryRow(
		"SELECT id, name, quantity, unit_coast, measure FROM products WHERE id = $1",
		id,
	).Scan(&product.ID, &product.Name, &product.Quantity, &product.UnitCost, &product.Measure)

	if err != nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var request models.ProductRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	if request.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}
	if request.Quantity < 0 {
		http.Error(w, "Quantity cannot negative", http.StatusBadRequest)
		return
	}
	if request.UnitCost < 0 {
		http.Error(w, "Unit cost cannot negative", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var id int
	err = db.QueryRow(
		"INSERT INTO products (name, quantity, unit_coast, measure) VALUES ($1, $2, $3, $4) RETURNING id",
		request.Name, request.Quantity, request.UnitCost, request.Measure,
	).Scan(&id)

	if err != nil {
		http.Error(w, "Failed create product: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]int{"id": id}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	var request models.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}

	if request.Name == "" {
		http.Error(w, "Name required", http.StatusBadRequest)
		return
	}
	if request.Quantity < 0 {
		http.Error(w, "Quantity cannot negative", http.StatusBadRequest)
		return
	}
	if request.UnitCost < 0 {
		http.Error(w, "Unit cost cannot negative", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	result, err := db.Exec(
		"UPDATE products SET name = $1, quantity = $2, unit_coast = $3, measure = $4 WHERE id = $5",
		request.Name, request.Quantity, request.UnitCost, request.Measure, id,
	)

	if err != nil {
		http.Error(w, "Failed update product: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	result, err := db.Exec("DELETE FROM products WHERE id = $1", id)
	if err != nil {
		http.Error(w, "Failed delete product: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}
