package handlers

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"trello-be/models"
	"trello-be/store"
)

type ColumnHandler struct {
	store *store.Store
}

func NewColumnHandler(s *store.Store) *ColumnHandler {
	return &ColumnHandler{store: s}
}

func (h *ColumnHandler) List(w http.ResponseWriter, r *http.Request) {
	columns, err := h.store.GetColumns()
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if columns == nil {
		columns = []models.Column{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(columns)
}

func (h *ColumnHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Title == "" {
		http.Error(w, "invalid body: title required", http.StatusBadRequest)
		return
	}
	maxPos, err := h.store.GetMaxColumnPosition()
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	col := models.Column{
		ID:       fmt.Sprintf("%d", rand.Int63()),
		Title:    body.Title,
		Color:    "",
		Position: maxPos + 1,
	}
	if err := h.store.AddColumn(col); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(col)
}

func (h *ColumnHandler) Update(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	colID := parts[2]

	var body struct {
		Title    *string  `json:"title"`
		Color    *string  `json:"color"`
		Position *float64 `json:"position"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	updated, err := h.store.UpdateColumnFields(colID, body.Title, body.Color, body.Position)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if !updated {
		http.Error(w, "column not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ColumnHandler) Delete(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	colID := parts[2]
	deleted, err := h.store.DeleteColumn(colID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if !deleted {
		http.Error(w, "column not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
