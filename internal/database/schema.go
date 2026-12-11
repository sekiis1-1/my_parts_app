package database

import (
	"fmt"
	"log"
	"my_parts_app/internal/handler"
	"my_parts_app/internal/model"
	"os"
	"path/filepath"

	"github.com/cockroachdb/errors"
)

// InitSchema はテーブル生成と初期シードデータ投入
func InitSchema() error {
	// 外部キー制約の有効化
	if err := DB.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
		return errors.Wrap(err, "外部キー有効化エラー")
	}

	// GORM による全テーブルの自動生成・更新 (AutoMigrate)
	err := DB.AutoMigrate(
		&model.Category{},
		&model.SubCategory{},
		&model.SmallCategory{},
		&model.Item{},
		&model.Supplier{},
		&model.SupplierItem{},
		&model.ItemPrice{},
		// &model.Warehouse{},
		&model.Employee{},
		// &model.Stock{},
		// &model.StockTransaction{},
		// &model.ManagedAsset{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderSite{},
		&model.PurchaseOrderItem{},
		&model.Maker{},
	)
	if err != nil {
		return errors.Wrap(err, "AutoMigrate スキーマ作成失敗")
	}

	fmt.Println("GORM AutoMigrate スキーマ作成が完了しました")
	return nil
}

type initialCSVTarget struct {
	TargetType string
	FileName   string
	Label      string
}

// ImportInitialCSVFiles は初回起動時（categories テーブルが空の場合）のみ、
// 指定された順番で初期CSVファイルを取り込みます
func ImportInitialCSVFiles(csvHandler *handler.CsvHandler, csvDir string) error {
	if csvHandler == nil {
		return errors.New("csvHandler が nil です")
	}

	// すでにデータが存在する場合は初回起動ではないためスキップ
	var categoryCount int64
	if err := DB.Model(&model.Category{}).Count(&categoryCount).Error; err != nil {
		return errors.Wrap(err, "初回起動判定エラー")
	}
	if categoryCount > 0 {
		log.Printf("[InitialCSV] 既存データが存在するため初期CSVインポートをスキップします (categories: %d件)", categoryCount)
		return nil
	}

	targets := []initialCSVTarget{
		{TargetType: "categories", FileName: "categories_sample.csv", Label: "大分類マスタ"},
		{TargetType: "sub_categories", FileName: "sub_categories_sample.csv", Label: "中分類マスタ"},
		{TargetType: "small_categories", FileName: "small_categories_sample.csv", Label: "小分類マスタ"},
		{TargetType: "makers", FileName: "makers_sample.csv", Label: "メーカーマスタ"},
		{TargetType: "employees", FileName: "employees_sample.csv", Label: "従業員マスタ"},
		{TargetType: "suppliers", FileName: "suppliers_sample.csv", Label: "仕入先マスタ"},
		{TargetType: "items", FileName: "items_sample.csv", Label: "品目マスタ"},
		{TargetType: "supplier_items", FileName: "supplier_items_sample.csv", Label: "仕入先別品目"},
		{TargetType: "item_prices", FileName: "item_prices_sample.csv", Label: "仕入単価履歴"},
		{TargetType: "purchase_orders", FileName: "purchase_orders_sample.csv", Label: "発注ヘッダ"},
		{TargetType: "purchase_order_sites", FileName: "purchase_order_sites_sample.csv", Label: "発注先現場・号機"},
		{TargetType: "purchase_order_items", FileName: "purchase_order_items_sample.csv", Label: "発注明細"},
	}

	log.Printf("[InitialCSV] 初回起動を検知しました。指定CSVファイルのインポートを開始します (ディレクトリ: %s)", csvDir)

	for i, t := range targets {
		filePath := filepath.Join(csvDir, t.FileName)
		if _, err := os.Stat(filePath); err != nil {
			return errors.Wrapf(err, "[%d/%d] %s (%s) の確認に失敗しました", i+1, len(targets), t.Label, filePath)
		}

		log.Printf("[InitialCSV] (%d/%d) %s (%s) を取り込み中...", i+1, len(targets), t.Label, t.FileName)
		if err := csvHandler.ImportFromFile(t.TargetType, filePath); err != nil {
			return errors.Wrapf(err, "[%d/%d] %s (%s) のインポート失敗", i+1, len(targets), t.Label, filePath)
		}
	}

	log.Printf("[InitialCSV] 全 %d ファイルの初期CSVインポートが完了しました", len(targets))
	return nil
}
