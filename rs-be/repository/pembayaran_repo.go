package repository

import (
	"database/sql"
	"fmt"

	"github.com/FpSbd/rs-be/models"
)

// PembayaranRepository defines the contract for PEMBAYARAN data access.
type PembayaranRepository interface {
	FindAll() ([]models.Pembayaran, error)
	FindByID(id string) (*models.Pembayaran, error)
	FindByPasienID(idPasien string) ([]models.Pembayaran, error)
	Settle(id, metodePembayaran string) error
}

type pembayaranRepository struct {
	db *sql.DB
}

// NewPembayaranRepository constructs a PembayaranRepository backed by MySQL.
func NewPembayaranRepository(db *sql.DB) PembayaranRepository {
	return &pembayaranRepository{db: db}
}

const pembayaranCols = `id_pembayaran, id_pasien, id_rekam_medis, tanggal_bayar, total_tagihan, metode_pembayaran, status_pembayaran`

func scanPembayaran(row interface{ Scan(...any) error }) (models.Pembayaran, error) {
	var p models.Pembayaran
	err := row.Scan(&p.IDPembayaran, &p.IDPasien, &p.IDRekamMedis, &p.TanggalBayar, &p.TotalTagihan, &p.MetodePembayaran, &p.StatusPembayaran)
	return p, err
}

func (r *pembayaranRepository) FindAll() ([]models.Pembayaran, error) {
	rows, err := r.db.Query(`SELECT ` + pembayaranCols + ` FROM PEMBAYARAN ORDER BY tanggal_bayar DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Pembayaran
	for rows.Next() {
		p, err := scanPembayaran(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	if items == nil {
		items = []models.Pembayaran{}
	}
	return items, nil
}

func (r *pembayaranRepository) FindByID(id string) (*models.Pembayaran, error) {
	row := r.db.QueryRow(`SELECT `+pembayaranCols+` FROM PEMBAYARAN WHERE id_pembayaran = ?`, id)
	p, err := scanPembayaran(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pembayaran with id %s not found", id)
	}
	return &p, err
}

func (r *pembayaranRepository) FindByPasienID(idPasien string) ([]models.Pembayaran, error) {
	rows, err := r.db.Query(`SELECT `+pembayaranCols+` FROM PEMBAYARAN WHERE id_pasien = ? ORDER BY tanggal_bayar DESC`, idPasien)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Pembayaran
	for rows.Next() {
		p, err := scanPembayaran(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	if items == nil {
		items = []models.Pembayaran{}
	}
	return items, nil
}

// Settle marks a PEMBAYARAN as "Lunas" and records the payment method.
func (r *pembayaranRepository) Settle(id, metodePembayaran string) error {
	query := `UPDATE PEMBAYARAN SET status_pembayaran='Lunas', metode_pembayaran=?, tanggal_bayar=NOW() WHERE id_pembayaran=?`
	result, err := r.db.Exec(query, metodePembayaran, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("pembayaran with id %s not found", id)
	}
	return nil
}
