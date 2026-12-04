package handler

import (
	"encoding/json"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"net/http"
)

type CategoryHandler struct {
	service service.CategoryService
}

func NewCategoryHandler(service service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// HandleCategories: 大分類 API (/api/categories)
func (h *CategoryHandler) HandleCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		list, err := h.service.GetAllCategories()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var c model.Category
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertCategory(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "保存が完了しました"})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}

// HandleSubCategories: 中分類 API (/api/categories/sub)
func (h *CategoryHandler) HandleSubCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		categoryID := r.URL.Query().Get("category_id")
		var (
			list []model.SubCategory
			err  error
		)
		if categoryID == "" {
			list, err = h.service.GetAllSubCategories()
		} else {
			list, err = h.service.GetSubCategoriesByCategoryID(categoryID)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if list == nil {
			list = []model.SubCategory{}
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var sub model.SubCategory
		if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertSubCategory(&sub); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "保存が完了しました"})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}

// HandleSmallCategories: 小分類 API (/api/categories/small)
func (h *CategoryHandler) HandleSmallCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		subCategoryID := r.URL.Query().Get("sub_category_id")
		var (
			list []model.SmallCategory
			err  error
		)
		if subCategoryID == "" {
			list, err = h.service.GetAllSmallCategories()
		} else {
			list, err = h.service.GetSmallCategoriesBySubCategoryID(subCategoryID)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if list == nil {
			list = []model.SmallCategory{}
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var small model.SmallCategory
		if err := json.NewDecoder(r.Body).Decode(&small); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertSmallCategory(&small); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "保存が完了しました"})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}
