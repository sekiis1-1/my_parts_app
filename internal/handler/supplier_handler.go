package handler

import (
	"encoding/json"
	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
	"my_parts_app/internal/utils"
	"net/http"
)

// SupplierHandler は仕入先マスタのHTTPリクエストを処理するハンドラです
type SupplierHandler struct {
	service service.SupplierService
}

// NewSupplierHandler は新しい SupplierHandler を作成します
func NewSupplierHandler(service service.SupplierService) *SupplierHandler {
	return &SupplierHandler{service: service}
}

// HandleSuppliers は仕入先マスタの一覧取得および登録を受け付けます
func (h *SupplierHandler) HandleSuppliers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		list, err := h.service.GetAllSuppliers()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var s model.Supplier
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertSupplier(&s); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "保存が完了しました"})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}

// HandleSupplierItems: 取扱品目 API (/api/supplier-items)
func (h *SupplierHandler) HandleSupplierItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		supplierID := utils.NormalizeText(r.URL.Query().Get("supplier_id"))
		itemID := utils.NormalizeText(r.URL.Query().Get("item_id"))

		if supplierID != "" {
			list, err := h.service.GetSupplierItemsBySupplierID(supplierID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(list)
			return
		}

		if itemID != "" {
			list, err := h.service.GetSupplierItemsByItemID(itemID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(list)
			return
		}

		// ★ 修正: パラメータ未指定の場合は全件取得 (GetAllSupplierItems)
		list, err := h.service.GetAllSupplierItems()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var si model.SupplierItem
		if err := json.NewDecoder(r.Body).Decode(&si); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.UpsertSupplierItem(&si); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "取扱品目を保存しました"})
	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}

// HandlePriceHistory: 単価履歴 API (/api/supplier-items/prices)
func (h *SupplierHandler) HandlePriceHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch r.Method {
	case http.MethodGet:
		supplierID := utils.NormalizeText(r.URL.Query().Get("supplier_id"))
		itemID := utils.NormalizeText(r.URL.Query().Get("item_id"))

		// ★ 修正: 両方のパラメータが揃っている場合のみ特定の履歴を取得
		if supplierID != "" && itemID != "" {
			list, err := h.service.GetPriceHistory(supplierID, itemID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			json.NewEncoder(w).Encode(list)
			return
		}

		// ★ 修正: パラメータが未指定の場合は全件取得 (GetAllItemPrices)
		list, err := h.service.GetAllItemPrices()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(list)

	case http.MethodPost:
		var ip model.ItemPrice
		if err := json.NewDecoder(r.Body).Decode(&ip); err != nil {
			http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
			return
		}
		if err := h.service.AddItemPrice(&ip); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "価格改定履歴を追加保存しました"})

	default:
		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
	}
}
