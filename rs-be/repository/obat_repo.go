package repository

import (
	"database/sql"
	"fmt"

	"github.com/FpSbd/rs-be/models"
)

// ObatRepository defines the contract for OBAT data access.
type ObatRepository interface {
	FindAll() ([]models.Obat, error)
	FindByID(id string) (*models.Obat, error)
	Create(obat *models.Obat) error
	Update(obat *models.Obat) error
	Delete(id string) error
}

type obatRepository struct {
	db *sql.DB
}

// NewObatRepository constructs an ObatRepository backed by MySQL.
func NewObatRepository(db *sql.DB) ObatRepository {
	return &obatRepository{db: db}
}

const obatCols = `id_obat, nama_obat, kategori, stok, satuan, harga, tanggal_expired`

func scanObat(row interface{ Scan(...any) error }) (models.Obat, error) {
	var o models.Obat
	err := row.Scan(&o.IDObat, &o.NamaObat, &o.Kategori, &o.Stok, &o.Satuan, &o.Harga, &o.TanggalExpired)
	return o, err
}

func (r *obatRepository) FindAll() ([]models.Obat, error) {
	rows, err := r.db.Query(`SELECT ` + obatCols + ` FROM OBAT ORDER BY nama_obat`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var obats []models.Obat
	for rows.Next() {
		o, err := scanObat(rows)
		if err != nil {
			return nil, err
		}
		obats = append(obats, o)
	}
	if obats == nil {
		obats = []models.Obat{}
	}
	return obats, nil
}

func (r *obatRepository) FindByID(id string) (*models.Obat, error) {
	row := r.db.QueryRow(`SELECT `+obatCols+` FROM OBAT WHERE id_obat = ?`, id)
	o, err := scanObat(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("obat with id %s not found", id)
	}
	return &o, err
}

func (r *obatRepository) Create(obat *models.Obat) error {
	query := `INSERT INTO OBAT (id_obat, nama_obat, kategori, stok, satuan, harga, tanggal_expired) VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, obat.IDObat, obat.NamaObat, obat.Kategori, obat.Stok, obat.Satuan, obat.Harga, obat.TanggalExpired)
	return err
}

func (r *obatRepository) Update(obat *models.Obat) error {
	query := `UPDATE OBAT SET nama_obat=?, kategori=?, stok=?, satuan=?, harga=?, tanggal_expired=? WHERE id_obat=?`
	_, err := r.db.Exec(query, obat.NamaObat, obat.Kategori, obat.Stok, obat.Satuan, obat.Harga, obat.TanggalExpired, obat.IDObat)
	return err
}

func (r *obatRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM OBAT WHERE id_obat = ?`, id)
	return err
}
