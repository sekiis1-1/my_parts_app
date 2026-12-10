## ディレクトリ構成

```text
my_parts_app/
├── cmd/
│   └── server/
│       └── main.go                  # アプリ起動、依存関係注入（DI）、サーバー開始
├── internal/                        # 外部非公開ビジネスロジック・レイヤー
│   ├── config/
│   │   └── config.go                # 設定ファイル（config.json）読み込み・構造体定義
│   ├── database/
│   │   ├── db.go                    # DB接続（SQLite）設定
│   │   ├── schema.go                # テーブル初期化・スキーマ定義
│   │   └── migrations/              # テーブル作成・変更用SQLファイル
│   ├── model/                       # ER図に基づくデータ構造体（Struct）定義
│   │   ├── category.go              # Categories, SubCategories, SmallCategories
│   │   ├── maker.go                 # Makers
│   │   ├── item.go                  # Items
│   │   ├── supplier.go              # Suppliers, SupplierItems, ItemPrices
│   │   ├── purchase_order.go        # PurchaseOrders, PurchaseOrderSites, PurchaseOrderItems
│   │   ├── stock.go                 # Warehouses, Stock, StockTransactions
│   │   └── asset.go                 # ManagedAssets, Employees
│   ├── repository/                  # SQLiteへのSQL実行・データアクセス
│   │   ├── category_repository.go
│   │   ├── maker_repository.go
│   │   ├── item_repository.go
│   │   ├── supplier_repository.go   # 単価Upsert制御等
│   │   ├── purchase_order_repository.go
│   │   ├── stock_repository.go
│   │   ├── warehouse_repository.go
│   │   ├── employee_repository.go
│   │   └── asset_repository.go
│   ├── service/                     # ビジネスロジック・バリデーション
│   │   ├── category_service.go
│   │   ├── maker_service.go
│   │   ├── item_service.go          # 自動採番ロジック等
│   │   ├── supplier_service.go
│   │   ├── purchase_order_service.go # 三層発注登録・一括発注・入荷確定処理
│   │   ├── stock_service.go         # 在庫計算・入出庫処理
│   │   ├── warehouse_service.go
│   │   ├── employee_service.go
│   │   └── asset_service.go         # シリアル貸与・返却処理
│   ├── backup/                      # VACUUM INTO呼び出し・世代管理タイマー処理
│   │   └── backup.go
│   └── handler/                     # HTTPリクエスト解析・レスポンス返却
│       ├── category_handler.go
│       ├── maker_handler.go
│       ├── item_handler.go
│       ├── supplier_handler.go
│       ├── purchase_order_handler.go
│       ├── warehouse_handler.go
│       ├── employee_handler.go
│       ├── stock_handler.go
│       ├── asset_handler.go
│       └── csv_handler.go           # 全Serviceを束ねるCSV入出力API
├── frontend/                        # Vue 3 フロントエンドプロジェクト
│   ├── index.html                   # エントリHTMLテンプレート
│   ├── src/
│   │   ├── api.js                   # マスタデータ取得・登録用API呼び出し共通モジュール
│   │   ├── composables/             # ロジック分離Composable・カスタムディレクティブ
│   │   │   ├── useAutoResize.js     # textarea自動高さ拡張ディレクティブ（vAutoResize）
│   │   │   ├── useCsvManager.js     # CSVエクスポート/インポート状態管理・進捗制御
│   │   │   ├── useFocus.js          # 自動フォーカスディレクティブ（vFocus）
│   │   │   ├── useItems.js          # 品目管理の状態・類似検索・ソート・CRUDロジック
│   │   │   ├── usePurchase.js       # 発注管理（仕入先起点/現場起点/履歴・入荷）ロジック
│   │   │   └── useSimilarItemSearch.js # 品目マスタ類似検索・明細行追加汎用ロジック
│   │   ├── components/              # 各画面UIコンポーネント
│   │   │   ├── item_manager/
│   │   │   │   ├── ItemManager.vue      # 品目管理親コンポーネント・CSV出力
│   │   │   │   ├── ItemRegisterForm.vue # 新規品目登録・コピー予測変換・採番プレビュー
│   │   │   │   ├── ItemSearchPanel.vue  # 類似検索・メーカー絞り込み・ソートパネル
│   │   │   │   ├── ItemTable.vue        # 登録済み品目一覧テーブル
│   │   │   │   └── ItemDetailModal.vue  # 品目詳細表示・編集モーダル
│   │   │   ├── purchase_manager/
│   │   │   │   ├── PurchaseManager.vue   # 発注・入荷管理親コンポーネント（タブ切替）
│   │   │   │   ├── SupplierOrderForm.vue # 仕入先指定発注フォーム（三層構造）
│   │   │   │   ├── SiteBulkOrderForm.vue # 現場起点一括発注フォーム
│   │   │   │   └── PurchaseHistory.vue   # 発注履歴一覧・三層展開・入荷確定処理
│   │   │   ├── csv_manager/
│   │   │   │   ├── CsvManager.vue       # CSV一括データ管理親コンポーネント
│   │   │   │   ├── CsvExportCard.vue    # CSVエクスポートカード（個別12種＋一括）
│   │   │   │   └── CsvImportCard.vue    # CSVインポートカード（外部キー順案内・進捗表示）
│   │   │   ├── StockManager.vue     # 拠点別在庫・入出庫管理
│   │   │   └── AssetManager.vue     # 社内資産・シリアル貸与返却管理
│   │   ├── App.vue                  # メイン画面・ナビゲーションタブ・共通スタイル
│   │   ├── style.css                # ベースCSSカスタムプロパティ・テーマ定義
│   │   ├── main.ts                  # アプリケーションエントリポイント
│   │   └── env.d.ts                 # TypeScript型定義
│   ├── vite.config.ts               # Viteビルド設定
│   ├── package.json
│   └── dist/                        # ビルド成果物（go:embed対象）
├── embed.go                         # frontend/dist を go:embed する定義ファイル
├── backups/                         # 自動生成されるバックアップ保管先
├── go.mod
├── go.sum
├── config.json                      # アプリ設定ファイル
├── database.sqlite                  # 本番DBファイル
├── build.bat                        # ビルド＋.exe化ワンクリックスクリプト
└── setup_startup.bat                # スタートアップ自動起動登録スクリプト
