package handler

// import (
// 	"encoding/json"
// 	"my_parts_app/internal/model"
// 	"my_parts_app/internal/service"
// 	"net/http"
// )

// type AssetHandler struct {
// 	service service.AssetService
// }

// func NewAssetHandler(service service.AssetService) *AssetHandler {
// 	return &AssetHandler{service: service}
// }

// func (h *AssetHandler) HandleAssets(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	if r.Method != http.MethodGet {
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	status := r.URL.Query().Get("status")
// 	list, err := h.service.GetAssets(status)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	json.NewEncoder(w).Encode(list)
// }

// func (h *AssetHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	var asset model.ManagedAsset
// 	if err := json.NewDecoder(r.Body).Decode(&asset); err != nil {
// 		http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
// 		return
// 	}

// 	if err := h.service.RegisterAsset(&asset); err != nil {
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}

// 	w.WriteHeader(http.StatusCreated)
// 	json.NewEncoder(w).Encode(map[string]string{"message": "社内資産を登録しました", "asset_id": asset.AssetID})
// }

// func (h *AssetHandler) HandleAssign(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	var req model.AssignAssetRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
// 		return
// 	}

// 	if err := h.service.AssignAsset(req.AssetID, req.EmployeeID); err != nil {
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}

// 	json.NewEncoder(w).Encode(map[string]string{"message": "資産を貸与しました"})
// }

// func (h *AssetHandler) HandleReturn(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	var req model.ReturnAssetRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "無効なリクエストボディです", http.StatusBadRequest)
// 		return
// 	}

// 	if err := h.service.ReturnAsset(req.AssetID); err != nil {
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}

// 	json.NewEncoder(w).Encode(map[string]string{"message": "資産が返却されました"})
// }

// func (h *AssetHandler) HandleEmployeeAssets(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json; charset=utf-8")
// 	if r.Method != http.MethodGet {
// 		http.Error(w, "許可されていないメソッドです", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	employeeID := r.URL.Query().Get("employee_id")
// 	list, err := h.service.GetAssetsByEmployee(employeeID)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusBadRequest)
// 		return
// 	}
// 	json.NewEncoder(w).Encode(list)
// }
