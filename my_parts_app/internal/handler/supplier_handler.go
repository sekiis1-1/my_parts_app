package handler

import (
	"encoding/json"
	"net/http"

	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
)

type SupplierHandler struct {
	service *service.SupplierService
}

func NewSupplierHandler(service *service.SupplierService) *SupplierHandler {
	return &SupplierHandler{service: service}
}

func (h *SupplierHandler) HandleSuppliers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		suppliers, err := h.service.GetSuppliers()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(suppliers)

	case http.MethodPost:
		var supplier model.Supplier
		if err := json.NewDecoder(r.Body).Decode(&supplier); err != nil {
			http.Error(w, "無効なJSONデータです", http.StatusBadRequest)
			return
		}

		if err := h.service.CreateSupplier(&supplier); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(supplier)

	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}
