package handler

import (
	"encoding/json"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"net/http"
)

type ItemHandler struct {
	service service.ItemService
}

func NewItemHandler(service service.ItemService) *ItemHandler {
	return &ItemHandler{service: service}
}

// HandleItems: 品目CRUD API (/api/items)
func (h *ItemHandler) HandleItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		list, err := h.service.GetAllItems()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if list == nil {
			list = []model.Item{}
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var item model.Item
		if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertItem(&item); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "保存が完了しました",
			"item_id": item.ItemID,
			"item":    item,
		})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}

// HandleNextID: 自動採番プレビュー API (/api/items/next-id)
func (h *ItemHandler) HandleNextID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodGet {
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
		return
	}

	smallCategoryID := r.URL.Query().Get("small_category_id")
	nextID, err := h.service.GenerateNextItemID(smallCategoryID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"next_item_id": nextID,
	})
}
