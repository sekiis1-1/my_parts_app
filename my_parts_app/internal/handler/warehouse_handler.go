package handler

import (
	"encoding/json"
	"net/http"

	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
)

type WarehouseHandler struct {
	service *service.WarehouseService
}

func NewWarehouseHandler(service *service.WarehouseService) *WarehouseHandler {
	return &WarehouseHandler{service: service}
}

func (h *WarehouseHandler) HandleWarehouses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		warehouses, err := h.service.GetWarehouses()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(warehouses)

	case http.MethodPost:
		var wh model.Warehouse
		if err := json.NewDecoder(r.Body).Decode(&wh); err != nil {
			http.Error(w, "無効なJSONデータです", http.StatusBadRequest)
			return
		}

		if err := h.service.CreateWarehouse(&wh); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(wh)

	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}
