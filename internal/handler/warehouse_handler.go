package handler

// import (
// 	"encoding/json"
// 	"my_parts_app/internal/model"
// 	"my_parts_app/internal/service"
// 	"net/http"
// )

// type WarehouseHandler struct {
// 	service service.WarehouseService
// }

// func NewWarehouseHandler(service service.WarehouseService) *WarehouseHandler {
// 	return &WarehouseHandler{service: service}
// }

// // HandleWarehouses は倉庫マスタの一覧取得および登録を処理します
// func (h *WarehouseHandler) HandleWarehouses(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	switch r.Method {
// 	case http.MethodGet:
// 		list, err := h.service.GetAllWarehouses()
// 		if err != nil {
// 			http.Error(w, err.Error(), http.StatusInternalServerError)
// 			return
// 		}
// 		json.NewEncoder(w).Encode(list)
// 	case http.MethodPost:
// 		var wh model.Warehouse
// 		if err := json.NewDecoder(r.Body).Decode(&wh); err != nil {
// 			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
// 			return
// 		}
// 		if err := h.service.UpsertWarehouse(&wh); err != nil {
// 			http.Error(w, err.Error(), http.StatusBadRequest)
// 			return
// 		}
// 		w.WriteHeader(http.StatusOK)
// 		json.NewEncoder(w).Encode(map[string]string{"message": "保存が完了しました"})
// 	default:
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 	}
// }
