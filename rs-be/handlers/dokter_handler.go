package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/FpSbd/rs-be/models"
	"github.com/FpSbd/rs-be/repository"
)

// DokterHandler handles HTTP requests for the DOKTER resource.
type DokterHandler struct {
	repo repository.DokterRepository
}

// NewDokterHandler constructs a DokterHandler.
func NewDokterHandler(repo repository.DokterRepository) *DokterHandler {
	return &DokterHandler{repo: repo}
}

func (h *DokterHandler) List(c *gin.Context) {
	dokters, err := h.repo.FindAll()
	if err != nil {
		log.Printf("[DokterHandler.List] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data dokter")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data dokter berhasil diambil", dokters)
}

func (h *DokterHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	dokter, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Dokter tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data dokter berhasil diambil", dokter)
}

type createDokterRequest struct {
	NamaDokter    string  `json:"nama_dokter"    binding:"required"`
	Spesialisasi  string  `json:"spesialisasi"   binding:"required"`
	NoStr         string  `json:"no_str"         binding:"required"`
	NoHp          string  `json:"no_hp"          binding:"required"`
	Email         *string `json:"email"`
	JadwalPraktik *string `json:"jadwal_praktik"`
}

func (h *DokterHandler) Create(c *gin.Context) {
	var req createDokterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	dokter := &models.Dokter{
		IDDokter:      uuid.New().String(),
		NamaDokter:    req.NamaDokter,
		Spesialisasi:  req.Spesialisasi,
		NoStr:         req.NoStr,
		NoHp:          req.NoHp,
		Email:         req.Email,
		JadwalPraktik: req.JadwalPraktik,
	}

	if err := h.repo.Create(dokter); err != nil {
		log.Printf("[DokterHandler.Create] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal membuat data dokter")
		return
	}
	JSONSuccess(c, http.StatusCreated, "Dokter berhasil dibuat", dokter)
}

func (h *DokterHandler) Update(c *gin.Context) {
	id := c.Param("id")
	existing, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Dokter tidak ditemukan")
		return
	}

	var req createDokterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	existing.NamaDokter = req.NamaDokter
	existing.Spesialisasi = req.Spesialisasi
	existing.NoStr = req.NoStr
	existing.NoHp = req.NoHp
	existing.Email = req.Email
	existing.JadwalPraktik = req.JadwalPraktik

	if err := h.repo.Update(existing); err != nil {
		log.Printf("[DokterHandler.Update] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengupdate data dokter")
		return
	}
	JSONSuccess(c, http.StatusOK, "Dokter berhasil diupdate", existing)
}

func (h *DokterHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.repo.FindByID(id); err != nil {
		JSONError(c, http.StatusNotFound, "Dokter tidak ditemukan")
		return
	}
	if err := h.repo.Delete(id); err != nil {
		log.Printf("[DokterHandler.Delete] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menghapus dokter")
		return
	}
	JSONSuccess(c, http.StatusOK, "Dokter berhasil dihapus", nil)
}
