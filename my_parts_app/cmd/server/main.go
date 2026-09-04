package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/my_project/internal/database"
	"example.com/my_project/internal/handler"
)

func main() {
	// データベース接続
	db, err := database.InitDB("./app.db")
	if err != nil {
		log.Fatalf("DB初期化失敗: %v", err)
	}
	defer db.Close()

	fmt.Println("データベースの初期化が完了しました。 (app.db)")

	// ルーティング設定
	http.HandleFunc("/api/health", handler.HealthCheckHandler)

	port := ":8080"
	fmt.Printf("サーバー起動中: http://localhost%s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
