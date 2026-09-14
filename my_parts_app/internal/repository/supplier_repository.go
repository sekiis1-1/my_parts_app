package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

// SupplierRepository は仕入先マスタのデータ操作を抽象化するインターフェースです
type SupplierRepository interface {
	UpsertSupplier(supplier *model.Supplier) error
	GetAllSuppliers() ([]model.Supplier, error)
}

// supplierRepository は仕入先マスタのデータ操作を実装する構造体です
type supplierRepository struct {
	db *sql.DB
}

// NewSupplierRepository は新しい SupplierRepository を作成します
func NewSupplierRepository(db *sql.DB) SupplierRepository {
	return &supplierRepository{db: db}
}

// UpsertSupplier は仕入先マスタのレコードを挿入または更新します
func (r *supplierRepository) UpsertSupplier(s *model.Supplier) error {
	query := `
	INSERT INTO suppliers (supplier_id, supplier_name, contact_person, phone, email, notes)
	VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(supplier_id) DO UPDATE SET
		supplier_name = excluded.supplier_name,
		contact_person = excluded.contact_person,
		phone = excluded.phone,
		email = excluded.email,
		notes = excluded.notes;
	`
	_, err := r.db.Exec(query, s.SupplierID, s.SupplierName, s.ContactPerson, s.Phone, s.Email, s.Notes)
	return err
}

// GetAllSuppliers は仕入先マスタの全レコードを取得します
func (r *supplierRepository) GetAllSuppliers() ([]model.Supplier, error) {
	query := `SELECT supplier_id, supplier_name, COALESCE(contact_person, ''), COALESCE(phone, ''), COALESCE(email, ''), COALESCE(notes, '') FROM suppliers ORDER BY supplier_id`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Supplier, 0)
	for rows.Next() {
		var s model.Supplier
		if err := rows.Scan(&s.SupplierID, &s.SupplierName, &s.ContactPerson, &s.Phone, &s.Email, &s.Notes); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}
