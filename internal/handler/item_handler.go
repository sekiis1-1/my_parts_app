package handler

import (
	"encoding/json"
	"net/http"

	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
)

type ItemHandler struct {
	service *service.ItemService
}

func NewItemHandler(service *service.ItemService) *ItemHandler {
	return &ItemHandler{service: service}
}

// HandleItems は GET（一覧取得）と POST（新規作成）を受け付けます
func (h *ItemHandler) HandleItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		items, err := h.service.GetItems()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(items)

	case http.MethodPost:
		var item model.Item
		// JSONリクエストボディを構造体に変換（デコード）
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			http.Error(w, "無効なJSONデータです", http.StatusBadRequest)
			return
		}

		if err := h.service.CreateItem(&item); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(item)

	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}
