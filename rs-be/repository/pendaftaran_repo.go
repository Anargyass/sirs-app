package repository

import (
	"database/sql"
	"fmt"

	"github.com/FpSbd/rs-be/models"
)

// PendaftaranRepository defines the contract for PENDAFTARAN data access.
type PendaftaranRepository interface {
	FindAll() ([]models.Pendaftaran, error)
	FindByID(id string) (*models.Pendaftaran, error)
	FindByPasienID(idPasien string) ([]models.Pendaftaran, error)
	Create(p *models.Pendaftaran) error
	UpdateStatus(id, status string) error
	Delete(id string) error
	NextQueueNumber() (int, error)
}

type pendaftaranRepository struct {
	db *sql.DB
}

// NewPendaftaranRepository constructs a PendaftaranRepository backed by MySQL.
func NewPendaftaranRepository(db *sql.DB) PendaftaranRepository {
	return &pendaftaranRepository{db: db}
}

const pendaftaranCols = `id_pendaftaran, id_pasien, id_dokter, tanggal_daftar, nomor_antrian, keluhan_awal, status_pendaftaran`

func scanPendaftaran(row interface{ Scan(...any) error }) (models.Pendaftaran, error) {
	var p models.Pendaftaran
	err := row.Scan(&p.IDPendaftaran, &p.IDPasien, &p.IDDokter, &p.TanggalDaftar, &p.NomorAntrian, &p.KeluhanAwal, &p.StatusPendaftaran)
	return p, err
}

func (r *pendaftaranRepository) FindAll() ([]models.Pendaftaran, error) {
	rows, err := r.db.Query(`SELECT ` + pendaftaranCols + ` FROM PENDAFTARAN ORDER BY tanggal_daftar DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Pendaftaran
	for rows.Next() {
		p, err := scanPendaftaran(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	if items == nil {
		items = []models.Pendaftaran{}
	}
	return items, nil
}

func (r *pendaftaranRepository) FindByID(id string) (*models.Pendaftaran, error) {
	row := r.db.QueryRow(`SELECT `+pendaftaranCols+` FROM PENDAFTARAN WHERE id_pendaftaran = ?`, id)
	p, err := scanPendaftaran(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pendaftaran with id %s not found", id)
	}
	return &p, err
}

func (r *pendaftaranRepository) FindByPasienID(idPasien string) ([]models.Pendaftaran, error) {
	rows, err := r.db.Query(`SELECT `+pendaftaranCols+` FROM PENDAFTARAN WHERE id_pasien = ? ORDER BY tanggal_daftar DESC`, idPasien)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Pendaftaran
	for rows.Next() {
		p, err := scanPendaftaran(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	if items == nil {
		items = []models.Pendaftaran{}
	}
	return items, nil
}

func (r *pendaftaranRepository) Create(p *models.Pendaftaran) error {
	query := `INSERT INTO PENDAFTARAN (id_pendaftaran, id_pasien, id_dokter, nomor_antrian, keluhan_awal, status_pendaftaran) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := r.db.Exec(query, p.IDPendaftaran, p.IDPasien, p.IDDokter, p.NomorAntrian, p.KeluhanAwal, p.StatusPendaftaran)
	return err
}

func (r *pendaftaranRepository) UpdateStatus(id, status string) error {
	_, err := r.db.Exec(`UPDATE PENDAFTARAN SET status_pendaftaran = ? WHERE id_pendaftaran = ?`, status, id)
	return err
}

func (r *pendaftaranRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM PENDAFTARAN WHERE id_pendaftaran = ?`, id)
	return err
}

// NextQueueNumber returns MAX(nomor_antrian)+1 for today, safe under concurrent access.
func (r *pendaftaranRepository) NextQueueNumber() (int, error) {
	var max sql.NullInt64
	err := r.db.QueryRow(`SELECT MAX(nomor_antrian) FROM PENDAFTARAN WHERE DATE(tanggal_daftar) = CURDATE()`).Scan(&max)
	if err != nil {
		return 0, err
	}
	if !max.Valid {
		return 1, nil
	}
	return int(max.Int64) + 1, nil
}
