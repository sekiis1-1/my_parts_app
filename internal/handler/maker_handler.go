package handler

import (
	"encoding/json"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"net/http"
)

type MakerHandler struct {
	service service.MakerService
}

func NewMakerHandler(service service.MakerService) *MakerHandler {
	return &MakerHandler{service: service}
}

// HandleMakers はメーカーマスタの一覧取得および登録を処理します
func (h *MakerHandler) HandleMakers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		list, err := h.service.GetAllMakers()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var m model.Maker
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertMaker(&m); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":    "保存が完了しました",
			"maker_id":   m.MakerID,
			"maker_name": m.MakerName,
		})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}
