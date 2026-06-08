package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/FpSbd/rs-be/models"
	"github.com/FpSbd/rs-be/repository"
)

// PendaftaranHandler handles HTTP requests for the PENDAFTARAN resource.
type PendaftaranHandler struct {
	repo repository.PendaftaranRepository
}

// NewPendaftaranHandler constructs a PendaftaranHandler.
func NewPendaftaranHandler(repo repository.PendaftaranRepository) *PendaftaranHandler {
	return &PendaftaranHandler{repo: repo}
}

func (h *PendaftaranHandler) List(c *gin.Context) {
	items, err := h.repo.FindAll()
	if err != nil {
		log.Printf("[PendaftaranHandler.List] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pendaftaran")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pendaftaran berhasil diambil", items)
}

func (h *PendaftaranHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	item, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Pendaftaran tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pendaftaran berhasil diambil", item)
}

func (h *PendaftaranHandler) ListByPasien(c *gin.Context) {
	idPasien := c.Param("id_pasien")
	items, err := h.repo.FindByPasienID(idPasien)
	if err != nil {
		log.Printf("[PendaftaranHandler.ListByPasien] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pendaftaran")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pendaftaran berhasil diambil", items)
}

type createPendaftaranRequest struct {
	IDPasien    string `json:"id_pasien"    binding:"required"`
	IDDokter    string `json:"id_dokter"    binding:"required"`
	KeluhanAwal string `json:"keluhan_awal" binding:"required"`
}

// Create handles Flow A — Registration. idKamar is left NULL (outpatient by default).
func (h *PendaftaranHandler) Create(c *gin.Context) {
	var req createPendaftaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	antrian, err := h.repo.NextQueueNumber()
	if err != nil {
		log.Printf("[PendaftaranHandler.Create] queue error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mendapatkan nomor antrian")
		return
	}

	pendaftaran := &models.Pendaftaran{
		IDPendaftaran:     uuid.New().String(),
		IDPasien:          req.IDPasien,
		IDDokter:          req.IDDokter,
		NomorAntrian:      antrian,
		KeluhanAwal:       req.KeluhanAwal,
		StatusPendaftaran: "Menunggu",
	}

	if err := h.repo.Create(pendaftaran); err != nil {
		log.Printf("[PendaftaranHandler.Create] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal membuat pendaftaran")
		return
	}
	JSONSuccess(c, http.StatusCreated, "Pendaftaran berhasil dibuat", pendaftaran)
}

// UpdateStatus handles PUT /api/pendaftaran/:id/status
func (h *PendaftaranHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Status tidak valid")
		return
	}
	if err := h.repo.UpdateStatus(id, req.Status); err != nil {
		log.Printf("[PendaftaranHandler.UpdateStatus] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengupdate status")
		return
	}
	JSONSuccess(c, http.StatusOK, "Status pendaftaran berhasil diupdate", nil)
}

func (h *PendaftaranHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.repo.Delete(id); err != nil {
		JSONError(c, http.StatusInternalServerError, "Gagal menghapus pendaftaran")
		return
	}
	JSONSuccess(c, http.StatusOK, "Pendaftaran berhasil dihapus", nil)
}
