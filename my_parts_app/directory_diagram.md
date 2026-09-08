
```text
my_parts_app/
├── cmd/
│   └── server/
│       └── main.go            # アプリ起動、依存関係注入（DI）、サーバー開始
├── internal/                  # 外部パッケージ非公開ロジック[cite: 2]
│   ├── config/                # 設定ファイル（config.json）の読み込み・構造体定義[cite: 2]
│   ├── database/              # DB接続（SQLite）設定[cite: 2]
│   │   └── migrations/        # 【追加】テーブル作成・変更用SQLファイル
│   ├── model/                 # ER図に基づくデータ構造体（Struct）定義[cite: 2]
│   ├── repository/            # SQLiteへのSQL実行・データアクセス[cite: 2]
│   ├── service/               # 【追加】自動採番・在庫計算・バックアップ等のビジネスロジック
│   ├── backup/                # 【追加】VACUUM INTO呼び出し・旧世代削除のタイマー処理[cite: 2]
│   └── handler/               # REST APIエンドポイント処理・HTTPルーティング[cite: 2]
├── frontend/                  # Vue 3 フロントエンドプロジェクト[cite: 2]
│   ├── src/                   # 画面コンポーネント・UIコード[cite: 2]
│   ├── package.json[cite: 2]
│   └── dist/                  # ビルド成果物[cite: 2]
├── embed.go                   # 【追加】frontend/dist を go:embed するための定義ファイル
├── backups/                   # 自動生成されるバックアップ保管先[cite: 2]
├── go.mod[cite: 2]
├── go.sum[cite: 2]
├── config.json                # アプリ設定[cite: 2]
├── database.sqlite            # 本番DBファイル[cite: 2]
├── build.bat                  # 【追加】フロントエンドビルド ＋ exe化をワンクリックで行うスクリプト
└── setup_startup.bat          # スタートアップ自動起動登録スクリプト[cite: 2]
```
