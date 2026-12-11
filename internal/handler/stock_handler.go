package handler

// import (
// 	"encoding/json"
// 	"my_parts_app/internal/model"
// 	"my_parts_app/internal/service"
// 	"net/http"
// )

// type StockHandler struct {
// 	service service.StockService
// }

// func NewStockHandler(service service.StockService) *StockHandler {
// 	return &StockHandler{service: service}
// }

// // HandleStock: 在庫一覧・照会 (/api/stock)
// func (h *StockHandler) HandleStock(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	if r.Method != http.MethodGet {
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	warehouseID := r.URL.Query().Get("warehouse_id")
// 	itemID := r.URL.Query().Get("item_id")

// 	list, err := h.service.GetStocks(warehouseID, itemID)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	json.NewEncoder(w).Encode(list)
// }

// // HandleTransactions: 入出庫登録・履歴取得 (/api/stock/transactions)
// func (h *StockHandler) HandleTransactions(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	switch r.Method {
// 	case http.MethodGet:
// 		warehouseID := r.URL.Query().Get("warehouse_id")
// 		itemID := r.URL.Query().Get("item_id")

// 		list, err := h.service.GetTransactions(warehouseID, itemID)
// 		if err != nil {
// 			http.Error(w, err.Error(), http.StatusInternalServerError)
// 			return
// 		}
// 		json.NewEncoder(w).Encode(list)

// 	case http.MethodPost:
// 		var tr model.StockTransaction
// 		if err := json.NewDecoder(r.Body).Decode(&tr); err != nil {
// 			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
// 			return
// 		}

// 		if err := h.service.ExecuteTransaction(&tr); err != nil {
// 			http.Error(w, err.Error(), http.StatusBadRequest)
// 			return
// 		}

// 		w.WriteHeader(http.StatusOK)
// 		json.NewEncoder(w).Encode(map[string]string{"message": "在庫トランザクションを正常に実行しました"})

// 	default:
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 	}
// }
