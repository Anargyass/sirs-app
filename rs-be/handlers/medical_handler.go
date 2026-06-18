package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/FpSbd/rs-be/models"
	"github.com/FpSbd/rs-be/repository"
)

// MedicalHandler orchestrates Flow B: MongoDB insert → MySQL bulk RESEP + PEMBAYARAN.
type MedicalHandler struct {
	db             *sql.DB
	rekamMedisRepo repository.RekamMedisRepository
	resepRepo      repository.ResepRepository
	pasienRepo     repository.PasienRepository
}

// NewMedicalHandler constructs a MedicalHandler.
func NewMedicalHandler(
	db *sql.DB,
	rmRepo repository.RekamMedisRepository,
	resepRepo repository.ResepRepository,
	pasienRepo repository.PasienRepository,
) *MedicalHandler {
	return &MedicalHandler{
		db:             db,
		rekamMedisRepo: rmRepo,
		resepRepo:      resepRepo,
		pasienRepo:     pasienRepo,
	}
}

// ResepItem represents a single drug line in a checkup request.
type ResepItem struct {
	IDObat      string `json:"id_obat"       binding:"required"`
	Dosis       string `json:"dosis"         binding:"required"`
	Jumlah      int    `json:"jumlah"        binding:"required,min=1"`
	AturanPakai string `json:"aturan_pakai"  binding:"required"`
}

// CheckupRequest is the request body for POST /api/checkup.
type CheckupRequest struct {
	IDPasien         string              `json:"id_pasien"          binding:"required"`
	IDDokter         string              `json:"id_dokter"          binding:"required"`
	Diagnosis        string              `json:"diagnosis"`
	Tindakan         string              `json:"tindakan"`
	HasilPemeriksaan string              `json:"hasil_pemeriksaan"`
	CatatanDokter    string              `json:"catatan_dokter"`
	HasilLabList     []models.HasilLab   `json:"hasil_lab,omitempty"`
	TandaVital       *models.TandaVital  `json:"tanda_vital,omitempty"`
	ResepItems       []ResepItem         `json:"resep_items"`
}

// CreateCheckup handles POST /api/checkup — the polyglot orchestration endpoint.
//
// Steps (best-effort rollback across MongoDB + MySQL):
//  1. Validate patient exists
//  2. Insert RekamMedis → MongoDB → obtain ObjectID hex
//  3. Begin MySQL transaction
//  4. For each resep item: check stock, INSERT RESEP, deduct stok OBAT
//  5. Fetch kamar tariff if patient is inpatient, calculate total_tagihan
//  6. INSERT PEMBAYARAN
//  7. Commit MySQL tx (rollback on failure + attempt MongoDB delete)
func (h *MedicalHandler) CreateCheckup(c *gin.Context) {
	var req CheckupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	// Step 1: Validate patient exists & fetch for room tariff later
	_, err := h.pasienRepo.FindByID(req.IDPasien)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Pasien tidak ditemukan")
		return
	}

	// Step 2: Insert to MongoDB
	rm := &models.RekamMedis{
		IDPasien:         req.IDPasien,
		IDDokter:         req.IDDokter,
		Diagnosis:        req.Diagnosis,
		Tindakan:         req.Tindakan,
		HasilPemeriksaan: req.HasilPemeriksaan,
		CatatanDokter:    req.CatatanDokter,
		BiayaJasaDokter:  100000.0,
		LamaRawatHari:    0,
		HasilLabList:     req.HasilLabList,
		TandaVital:       req.TandaVital,
	}
	mongoID, err := h.rekamMedisRepo.Create(rm)
	if err != nil {
		log.Printf("[MedicalHandler.CreateCheckup] MongoDB insert error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal membuat rekam medis")
		return
	}

	// Step 3: Begin MySQL transaction
	tx, err := h.db.Begin()
	if err != nil {
		log.Printf("[MedicalHandler.CreateCheckup] tx begin error: %v", err)
		h.rollbackMongo(mongoID)
		JSONError(c, http.StatusInternalServerError, "Gagal memulai transaksi")
		return
	}

	var totalObat float64

	// Step 4: Bulk insert RESEP + deduct stok for each drug
	for _, item := range req.ResepItems {
		var harga float64
		var stok int
		err := tx.QueryRow(`SELECT harga, stok FROM OBAT WHERE id_obat = ?`, item.IDObat).Scan(&harga, &stok)
		if err != nil {
			tx.Rollback()
			h.rollbackMongo(mongoID)
			JSONError(c, http.StatusNotFound, "Obat tidak ditemukan: "+item.IDObat)
			return
		}
		if stok < item.Jumlah {
			tx.Rollback()
			h.rollbackMongo(mongoID)
			JSONError(c, http.StatusBadRequest, "Stok tidak mencukupi untuk obat: "+item.IDObat)
			return
		}

		idResep := uuid.New().String()
		_, err = tx.Exec(
			`INSERT INTO RESEP (id_resep, id_rekam_medis, id_obat, dosis, jumlah, aturan_pakai) VALUES (?, ?, ?, ?, ?, ?)`,
			idResep, mongoID, item.IDObat, item.Dosis, item.Jumlah, item.AturanPakai,
		)
		if err != nil {
			tx.Rollback()
			h.rollbackMongo(mongoID)
			log.Printf("[MedicalHandler.CreateCheckup] RESEP insert error: %v", err)
			JSONError(c, http.StatusInternalServerError, "Gagal menyimpan resep")
			return
		}

		_, err = tx.Exec(`UPDATE OBAT SET stok = stok - ? WHERE id_obat = ?`, item.Jumlah, item.IDObat)
		if err != nil {
			tx.Rollback()
			h.rollbackMongo(mongoID)
			log.Printf("[MedicalHandler.CreateCheckup] stok update error: %v", err)
			JSONError(c, http.StatusInternalServerError, "Gagal mengupdate stok obat")
			return
		}

		totalObat += harga * float64(item.Jumlah)
	}

	// Step 5: Calculate initial bill (doctor fee + medicines)
	biayaJasaDokter := 100000.0
	totalTagihan := biayaJasaDokter + totalObat

	// Step 6: Insert PEMBAYARAN
	idPembayaran := uuid.New().String()
	_, err = tx.Exec(
		`INSERT INTO PEMBAYARAN (id_pembayaran, id_pasien, id_rekam_medis, total_tagihan, status_pembayaran) VALUES (?, ?, ?, ?, ?)`,
		idPembayaran, req.IDPasien, mongoID, totalTagihan, "Belum Lunas",
	)
	if err != nil {
		tx.Rollback()
		h.rollbackMongo(mongoID)
		log.Printf("[MedicalHandler.CreateCheckup] PEMBAYARAN insert error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal membuat tagihan pembayaran")
		return
	}

	// Step 7: Commit
	if err := tx.Commit(); err != nil {
		h.rollbackMongo(mongoID)
		log.Printf("[MedicalHandler.CreateCheckup] commit error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menyimpan data pemeriksaan")
		return
	}

	JSONSuccess(c, http.StatusCreated, "Pemeriksaan berhasil disimpan", gin.H{
		"id_rekam_medis":    mongoID,
		"id_pembayaran":     idPembayaran,
		"biaya_jasa_dokter": biayaJasaDokter,
		"biaya_obat":        totalObat,
		"total_tagihan":     totalTagihan,
	})
}

// GetRekamMedis handles GET /api/rekam-medis/:id
func (h *MedicalHandler) GetRekamMedis(c *gin.Context) {
	id := c.Param("id")
	rm, err := h.rekamMedisRepo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Rekam medis tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Rekam medis berhasil diambil", rm)
}

// ListByPasien handles GET /api/rekam-medis/pasien/:id_pasien
func (h *MedicalHandler) ListByPasien(c *gin.Context) {
	idPasien := c.Param("id_pasien")
	items, err := h.rekamMedisRepo.FindByPasienID(idPasien)
	if err != nil {
		log.Printf("[MedicalHandler.ListByPasien] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil rekam medis")
		return
	}
	JSONSuccess(c, http.StatusOK, "Rekam medis berhasil diambil", items)
}

// ListByDokter handles GET /api/rekam-medis/dokter/:id_dokter
func (h *MedicalHandler) ListByDokter(c *gin.Context) {
	idDokter := c.Param("id_dokter")
	items, err := h.rekamMedisRepo.FindByDokterID(idDokter)
	if err != nil {
		log.Printf("[MedicalHandler.ListByDokter] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil rekam medis dokter")
		return
	}
	JSONSuccess(c, http.StatusOK, "Rekam medis berhasil diambil", items)
}

// GetResepByRekamMedis handles GET /api/resep/rekam-medis/:id
func (h *MedicalHandler) GetResepByRekamMedis(c *gin.Context) {
	id := c.Param("id")
	items, err := h.resepRepo.FindByRekamMedisID(id)
	if err != nil {
		log.Printf("[MedicalHandler.GetResepByRekamMedis] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil resep")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data resep berhasil diambil", items)
}

// rollbackMongo is a best-effort compensating delete when MySQL tx fails.
// Failure is logged but not propagated — the MongoDB orphan can be cleaned manually.
func (h *MedicalHandler) rollbackMongo(hexID string) {
	if err := h.rekamMedisRepo.Delete(hexID); err != nil {
		log.Printf("[MedicalHandler.rollbackMongo] WARNING: orphaned MongoDB doc %s, manual cleanup required: %v", hexID, err)
	}
}
