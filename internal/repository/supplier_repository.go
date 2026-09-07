package repository

import (
	"database/sql"
	"my_parts_app/internal/model"
)

type SupplierRepository struct {
	db *sql.DB
}

func NewSupplierRepository(db *sql.DB) *SupplierRepository {
	return &SupplierRepository{db: db}
}

func (r *SupplierRepository) GetAll() ([]model.Supplier, error) {
	query := `SELECT supplier_id, supplier_name, contact_person, phone FROM suppliers`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suppliers []model.Supplier
	for rows.Next() {
		var s model.Supplier
		if err := rows.Scan(&s.SupplierID, &s.SupplierName, &s.ContactPerson, &s.Phone); err != nil {
			return nil, err
		}
		suppliers = append(suppliers, s)
	}
	return suppliers, nil
}

func (r *SupplierRepository) GetCount() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM suppliers`).Scan(&count)
	return count, err
}

func (r *SupplierRepository) Create(supplier *model.Supplier) error {
	query := `INSERT INTO suppliers (supplier_id, supplier_name, contact_person, phone) VALUES (?, ?, ?, ?)`
	_, err := r.db.Exec(query, supplier.SupplierID, supplier.SupplierName, supplier.ContactPerson, supplier.Phone)
	return err
}
