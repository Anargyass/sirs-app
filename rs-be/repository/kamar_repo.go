package repository

import (
	"database/sql"
	"fmt"

	"github.com/FpSbd/rs-be/models"
)

// KamarRepository defines the contract for KAMAR data access.
type KamarRepository interface {
	FindAll() ([]models.Kamar, error)
	FindByID(id string) (*models.Kamar, error)
	Create(kamar *models.Kamar) error
	Update(kamar *models.Kamar) error
	Delete(id string) error
}

type kamarRepository struct {
	db *sql.DB
}

// NewKamarRepository constructs a KamarRepository backed by MySQL.
func NewKamarRepository(db *sql.DB) KamarRepository {
	return &kamarRepository{db: db}
}

func (r *kamarRepository) FindAll() ([]models.Kamar, error) {
	query := `SELECT id_kamar, nomor_kamar, kelas_kamar, kapasitas, tarif_per_hari, status_kamar FROM KAMAR ORDER BY nomor_kamar`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kamars []models.Kamar
	for rows.Next() {
		var k models.Kamar
		if err := rows.Scan(&k.IDKamar, &k.NomorKamar, &k.KelasKamar, &k.Kapasitas, &k.TarifPerHari, &k.StatusKamar); err != nil {
			return nil, err
		}
		kamars = append(kamars, k)
	}
	if kamars == nil {
		kamars = []models.Kamar{}
	}
	return kamars, nil
}

func (r *kamarRepository) FindByID(id string) (*models.Kamar, error) {
	query := `SELECT id_kamar, nomor_kamar, kelas_kamar, kapasitas, tarif_per_hari, status_kamar FROM KAMAR WHERE id_kamar = ?`
	var k models.Kamar
	err := r.db.QueryRow(query, id).Scan(&k.IDKamar, &k.NomorKamar, &k.KelasKamar, &k.Kapasitas, &k.TarifPerHari, &k.StatusKamar)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("kamar with id %s not found", id)
	}
	return &k, err
}

func (r *kamarRepository) Create(kamar *models.Kamar) error {
	query := `INSERT INTO KAMAR (id_kamar, nomor_kamar, kelas_kamar, kapasitas, tarif_per_hari, status_kamar) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, kamar.IDKamar, kamar.NomorKamar, kamar.KelasKamar, kamar.Kapasitas, kamar.TarifPerHari, kamar.StatusKamar)
	return err
}

func (r *kamarRepository) Update(kamar *models.Kamar) error {
	query := `UPDATE KAMAR SET nomor_kamar=?, kelas_kamar=?, kapasitas=?, tarif_per_hari=?, status_kamar=? WHERE id_kamar=?`
	_, err := r.db.Exec(query, kamar.NomorKamar, kamar.KelasKamar, kamar.Kapasitas, kamar.TarifPerHari, kamar.StatusKamar, kamar.IDKamar)
	return err
}

func (r *kamarRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM KAMAR WHERE id_kamar = ?`, id)
	return err
}
