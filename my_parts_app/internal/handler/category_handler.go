package handler

import (
	"encoding/json"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"net/http"
)

// CategoryHandler は大分類マスタのHTTPリクエストを処理するハンドラです
type CategoryHandler struct {
	service service.CategoryService
}

// NewCategoryHandler は新しい CategoryHandler を作成します
func NewCategoryHandler(service service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// HandleCategories は大分類マスタの一覧取得および登録を受け付けます
func (h *CategoryHandler) HandleCategories(w http.ResponseWriter, r *http.Request) {
	// Content-TypeをJSONに設定
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		// 大分類マスタの一覧を取得
		list, err := h.service.GetAllCategories()
		// エラーが発生した場合は500エラーを返す
		if err != nil {
			// エラーが発生した場合は500エラーを返す
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// 取得した一覧をJSON形式で返す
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
