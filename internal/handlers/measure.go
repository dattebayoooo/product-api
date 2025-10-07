package handlers

import (
	"encoding/json"
	"net/http"
	"product-api/internal/database"
	"product-api/internal/models"
	"strconv"

	"github.com/gorilla/mux"
)

func GetMeasures(w http.ResponseWriter, r *http.Request) {
	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, name FROM measures")
	if err != nil {
		http.Error(w, "Fail query measures: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var measures []models.Measure
	for rows.Next() {
		var m models.Measure
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			http.Error(w, "Fail scan measure: "+err.Error(), http.StatusInternalServerError)
			return
		}
		measures = append(measures, m)
	}
	if err = rows.Err(); err != nil {
		http.Error(w, "err iterating measures "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(measures); err != nil {
		http.Error(w, "Failed to encode response: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func GetMeasure(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid measure ID", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var measure models.Measure
	err = db.QueryRow("SELECT id, name FROM measures WHERE id = $1", id).Scan(&measure.ID, &measure.Name)
	if err != nil {
		http.Error(w, "Measure not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(measure); err != nil {
		http.Error(w, "Failed to encode response: "+err.Error(), http.StatusInternalServerError)
	}
}

func CreateMeasure(w http.ResponseWriter, r *http.Request) {
	var request models.Measure

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if request.Name == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var id int
	err = db.QueryRow("INSERT INTO measures (name) VALUES ($1) RETURNING id", request.Name).Scan(&id)
	if err != nil {
		http.Error(w, "Failed create measure: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]int{"id": id}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response: "+err.Error(), http.StatusInternalServerError)
	}
}

func UpdateMeasure(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid measure ID", http.StatusBadRequest)
		return
	}

	var request models.Measure
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if request.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	result, err := db.Exec("UPDATE measures SET name = $1 WHERE id = $2", request.Name, id)
	if err != nil {
		http.Error(w, "Failed update measure: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "failed get rowsAffected: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Measure not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteMeasure(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	db, err := database.Connect()
	if err != nil {
		http.Error(w, "db connect failed "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	result, err := db.Exec("DELETE FROM measures WHERE id = $1", id)
	if err != nil {
		http.Error(w, "Failed delete measure: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "failed get rowsAffected: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Measure not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}
