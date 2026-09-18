package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"my_parts_app/internal/model"
	"my_parts_app/internal/service"
)

type PurchaseOrderHandler struct {
	poService service.PurchaseOrderService
}

func NewPurchaseOrderHandler(poService service.PurchaseOrderService) *PurchaseOrderHandler {
	return &PurchaseOrderHandler{poService: poService}
}

// ReceiveRequest 入荷処理の判定用リクエスト
type ReceiveRequest struct {
	WarehouseID string `json:"warehouse_id"`
	EmployeeID  string `json:"employee_id"`
}

// CreateOrder 単一の発注情報の新規登録 (POST /api/purchase-orders)
func (h *PurchaseOrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var order model.PurchaseOrder
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "無効なリクエストボディです: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.poService.CreateOrder(&order); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

// CreateBulkOrders 一括発注情報の新規登録 (POST /api/purchase-orders/bulk)
func (h *PurchaseOrderHandler) CreateBulkOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var input model.BulkCreatePurchaseOrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "無効なリクエストボディです: "+err.Error(), http.StatusBadRequest)
		return
	}

	createdOrders, err := h.poService.CreateBulkOrders(&input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdOrders)
}

// GetAllOrders 一覧取得 (GET /api/purchase-orders)
func (h *PurchaseOrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	orders, err := h.poService.GetAllOrders()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

// HandleOrderByID 詳細取得・入荷処理用ハンドラー
// GET  /api/purchase-orders/{id}
// POST /api/purchase-orders/{id}/items/{item_id}/receive
func (h *PurchaseOrderHandler) HandleOrderByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/purchase-orders/")
	parts := strings.Split(path, "/")

	orderID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "無効な発注IDです", http.StatusBadRequest)
		return
	}

	// GET /api/purchase-orders/{id}
	if len(parts) == 1 && r.Method == http.MethodGet {
		order, err := h.poService.GetOrderByID(orderID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if order == nil {
			http.Error(w, "対象の発注が見つかりません", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(order)
		return
	}

	// POST /api/purchase-orders/{id}/items/{item_id}/receive
	if len(parts) == 4 && parts[1] == "items" && parts[3] == "receive" && r.Method == http.MethodPost {
		orderItemID, err := strconv.Atoi(parts[2])
		if err != nil {
			http.Error(w, "無効な明細IDです", http.StatusBadRequest)
			return
		}

		var req ReceiveRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "無効なリクエストボディです: "+err.Error(), http.StatusBadRequest)
			return
		}

		err = h.poService.ReceiveOrderItem(orderID, orderItemID, req.WarehouseID, req.EmployeeID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "入荷処理および在庫の反映が完了しました",
		})
		return
	}

	http.Error(w, "Not Found", http.StatusNotFound)
}
