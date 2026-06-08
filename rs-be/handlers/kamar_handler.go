package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/FpSbd/rs-be/models"
	"github.com/FpSbd/rs-be/repository"
)

// KamarHandler handles HTTP requests for the KAMAR resource.
type KamarHandler struct {
	repo repository.KamarRepository
}

// NewKamarHandler constructs a KamarHandler.
func NewKamarHandler(repo repository.KamarRepository) *KamarHandler {
	return &KamarHandler{repo: repo}
}

// List godoc — GET /api/kamar
func (h *KamarHandler) List(c *gin.Context) {
	kamars, err := h.repo.FindAll()
	if err != nil {
		log.Printf("[KamarHandler.List] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data kamar")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data kamar berhasil diambil", kamars)
}

// GetByID godoc — GET /api/kamar/:id
func (h *KamarHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	kamar, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Kamar tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data kamar berhasil diambil", kamar)
}

type createKamarRequest struct {
	NomorKamar   string  `json:"nomor_kamar"    binding:"required"`
	KelasKamar   string  `json:"kelas_kamar"    binding:"required"`
	Kapasitas    int     `json:"kapasitas"      binding:"required,min=1"`
	TarifPerHari float64 `json:"tarif_per_hari" binding:"required,min=0"`
	StatusKamar  string  `json:"status_kamar"`
}

// Create godoc — POST /api/kamar
func (h *KamarHandler) Create(c *gin.Context) {
	var req createKamarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	status := req.StatusKamar
	if status == "" {
		status = "Tersedia"
	}

	kamar := &models.Kamar{
		IDKamar:      uuid.New().String(),
		NomorKamar:   req.NomorKamar,
		KelasKamar:   req.KelasKamar,
		Kapasitas:    req.Kapasitas,
		TarifPerHari: req.TarifPerHari,
		StatusKamar:  status,
	}

	if err := h.repo.Create(kamar); err != nil {
		log.Printf("[KamarHandler.Create] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal membuat data kamar")
		return
	}
	JSONSuccess(c, http.StatusCreated, "Kamar berhasil dibuat", kamar)
}

// Update godoc — PUT /api/kamar/:id
func (h *KamarHandler) Update(c *gin.Context) {
	id := c.Param("id")
	existing, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Kamar tidak ditemukan")
		return
	}

	var req createKamarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	existing.NomorKamar = req.NomorKamar
	existing.KelasKamar = req.KelasKamar
	existing.Kapasitas = req.Kapasitas
	existing.TarifPerHari = req.TarifPerHari
	if req.StatusKamar != "" {
		existing.StatusKamar = req.StatusKamar
	}

	if err := h.repo.Update(existing); err != nil {
		log.Printf("[KamarHandler.Update] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengupdate data kamar")
		return
	}
	JSONSuccess(c, http.StatusOK, "Kamar berhasil diupdate", existing)
}

// Delete godoc — DELETE /api/kamar/:id
func (h *KamarHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.repo.FindByID(id); err != nil {
		JSONError(c, http.StatusNotFound, "Kamar tidak ditemukan")
		return
	}
	if err := h.repo.Delete(id); err != nil {
		log.Printf("[KamarHandler.Delete] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menghapus kamar")
		return
	}
	JSONSuccess(c, http.StatusOK, "Kamar berhasil dihapus", nil)
}
