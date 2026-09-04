package handler

import (
	"net/http"
)

// HealthCheckHandler はシステムの動作状態を返すハンドラーです
func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok", "message": "社内パーツ管理システム API 正常動作中"}`))
}
