## ディレクトリ構成

```text
my_parts_app/
├── cmd/
│   └── server/
│       └── main.go                  # アプリ起動、依存関係注入（DI）、サーバー開始[cite: 1, 2, 3]
├── internal/                        # 外部非公開ビジネスロジック・レイヤー[cite: 1, 2]
│   ├── config/
│   │   └── config.go                # 設定ファイル（config.json）読み込み・構造体定義[cite: 1, 2, 3]
│   ├── database/
│   │   ├── db.go                    # DB接続（SQLite）設定[cite: 1, 2, 3]
│   │   ├── schema.go                # テーブル初期化・スキーマ定義[cite: 3, 5]
│   │   └── migrations/              # テーブル作成・変更用SQLファイル[cite: 1, 2]
│   ├── model/                       # ER図に基づくデータ構造体（Struct）定義[cite: 1, 2]
│   │   ├── category.go              # Categories, SubCategories, SmallCategories[cite: 2, 4]
│   │   ├── item.go                  # Items[cite: 2, 4]
│   │   ├── supplier.go              # Suppliers, SupplierItems, ItemPrices[cite: 2, 4]
│   │   ├── stock.go                 # Warehouses, Stock, StockTransactions[cite: 2, 4]
│   │   └── asset.go                 # ManagedAssets, Employees[cite: 2, 3, 4]
│   ├── repository/                  # SQLiteへのSQL実行・データアクセス[cite: 1, 2]
│   │   ├── category_repository.go
│   │   ├── item_repository.go
│   │   ├── supplier_repository.go
│   │   ├── stock_repository.go
│   │   ├── warehouse_repository.go[cite: 3, 5]
│   │   ├── employee_repository.go [cite: 3, 5]
│   │   └── asset_repository.go    [cite: 3]
│   ├── service/                     # ビジネスロジック・バリデーション[cite: 1, 2]
│   │   ├── category_service.go
│   │   ├── item_service.go          # 自動採番ロジック等
│   │   ├── supplier_service.go
│   │   ├── stock_service.go         # 在庫計算・入出庫処理[cite: 2, 3, 5]
│   │   ├── warehouse_service.go    [cite: 3, 5]
│   │   ├── employee_service.go     [cite: 3, 5]
│   │   └── asset_service.go         # シリアル貸与・返却処理[cite: 3]
│   ├── backup/                      # VACUUM INTO呼び出し・世代管理タイマー処理[cite: 1, 2, 3]
│   │   └── backup.go
│   └── handler/                     # HTTPリクエスト解析・レスポンス返却[cite: 1, 2]
│       ├── item_handler.go         [cite: 3, 5]
│       ├── supplier_handler.go     [cite: 3, 5]
│       ├── warehouse_handler.go    [cite: 3, 5]
│       ├── stock_handler.go        [cite: 3, 5]
│       ├── asset_handler.go        [cite: 3]
│       └── csv_handler.go           # 全Serviceを束ねるCSV入出力API[cite: 3, 5]
├── frontend/                        # Vue 3 フロントエンドプロジェクト[cite: 1, 2]
│   ├── src/
│   │   ├── components/              # 各画面UIコンポーネont
│   │   │   ├── ItemManager.vue      # 品目管理・自動採番プレビュー[cite: 2]
│   │   │   ├── StockManager.vue     # 在庫一覧・入出庫登録[cite: 2]
│   │   │   ├── AssetManager.vue     # 社内資産・シリアル貸与返却[cite: 3]
│   │   │   └── CsvManager.vue       # CSV一括インポート/エクスポート
│   │   ├── App.vue                  # メイン画面・ナビゲーションタブ[cite: 2, 3]
│   │   └── main.js (または main.ts)
│   ├── package.json[cite: 1, 2]
│   └── dist/                        # ビルド成果物（go:embed対象）[cite: 1, 2]
├── embed.go                         # frontend/dist を go:embed する定義ファイル[cite: 1, 2, 3]
├── backups/                         # 自動生成されるバックアップ保管先[cite: 1, 2, 3]
├── go.mod[cite: 1, 2]
├── go.sum[cite: 1, 2]
├── config.json                      # アプリ設定ファイル[cite: 1, 2, 3]
├── database.sqlite                  # 本番DBファイル[cite: 1, 2]
├── build.bat                        # ビルド＋.exe化ワンクリックスクリプト[cite: 1, 2]
└── setup_startup.bat                # スタートアップ自動起動登録スクリプト[cite: 1, 2]
```
