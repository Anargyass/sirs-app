package repository

import (
	"database/sql"

	"github.com/FpSbd/rs-be/models"
)

// ResepRepository defines the contract for RESEP data access.
type ResepRepository interface {
	FindByRekamMedisID(idRekamMedis string) ([]models.Resep, error)
	FindAll() ([]models.Resep, error)
}

type resepRepository struct {
	db *sql.DB
}

// NewResepRepository constructs a ResepRepository backed by MySQL.
func NewResepRepository(db *sql.DB) ResepRepository {
	return &resepRepository{db: db}
}

const resepCols = `id_resep, id_rekam_medis, id_obat, dosis, jumlah, aturan_pakai, tanggal_resep`

func (r *resepRepository) FindAll() ([]models.Resep, error) {
	rows, err := r.db.Query(`SELECT ` + resepCols + ` FROM RESEP ORDER BY tanggal_resep DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Resep
	for rows.Next() {
		var rs models.Resep
		if err := rows.Scan(&rs.IDResep, &rs.IDRekamMedis, &rs.IDObat, &rs.Dosis, &rs.Jumlah, &rs.AturanPakai, &rs.TanggalResep); err != nil {
			return nil, err
		}
		items = append(items, rs)
	}
	if items == nil {
		items = []models.Resep{}
	}
	return items, nil
}

func (r *resepRepository) FindByRekamMedisID(idRekamMedis string) ([]models.Resep, error) {
	rows, err := r.db.Query(`SELECT `+resepCols+` FROM RESEP WHERE id_rekam_medis = ?`, idRekamMedis)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Resep
	for rows.Next() {
		var rs models.Resep
		if err := rows.Scan(&rs.IDResep, &rs.IDRekamMedis, &rs.IDObat, &rs.Dosis, &rs.Jumlah, &rs.AturanPakai, &rs.TanggalResep); err != nil {
			return nil, err
		}
		items = append(items, rs)
	}
	if items == nil {
		items = []models.Resep{}
	}
	return items, nil
}
