package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/FpSbd/rs-be/models"
	"github.com/FpSbd/rs-be/repository"
)

// PasienHandler handles HTTP requests for the PASIEN resource.
type PasienHandler struct {
	repo repository.PasienRepository
}

// NewPasienHandler constructs a PasienHandler.
func NewPasienHandler(repo repository.PasienRepository) *PasienHandler {
	return &PasienHandler{repo: repo}
}

func (h *PasienHandler) List(c *gin.Context) {
	pasiens, err := h.repo.FindAll()
	if err != nil {
		log.Printf("[PasienHandler.List] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pasien")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pasien berhasil diambil", pasiens)
}

func (h *PasienHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	pasien, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Pasien tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pasien berhasil diambil", pasien)
}

type createPasienRequest struct {
	NIK           string  `json:"nik"            binding:"required,len=16"`
	NamaPasien    string  `json:"nama_pasien"    binding:"required"`
	JenisKelamin  string  `json:"jenis_kelamin"  binding:"required,oneof=L P"`
	TanggalLahir  string  `json:"tanggal_lahir"  binding:"required"`
	Alamat        string  `json:"alamat"         binding:"required"`
	NoHp          string  `json:"no_hp"          binding:"required"`
	GolonganDarah *string `json:"golongan_darah"`
	Email         *string `json:"email"`
}

func (h *PasienHandler) Create(c *gin.Context) {
	var req createPasienRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	pasien := &models.Pasien{
		IDPasien:      uuid.New().String(),
		NIK:           req.NIK,
		NamaPasien:    req.NamaPasien,
		JenisKelamin:  req.JenisKelamin,
		TanggalLahir:  req.TanggalLahir,
		Alamat:        req.Alamat,
		NoHp:          req.NoHp,
		GolonganDarah: req.GolonganDarah,
		Email:         req.Email,
	}

	if err := h.repo.Create(pasien); err != nil {
		log.Printf("[PasienHandler.Create] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mendaftarkan pasien: "+err.Error())
		return
	}
	JSONSuccess(c, http.StatusCreated, "Pasien berhasil didaftarkan", pasien)
}

func (h *PasienHandler) Update(c *gin.Context) {
	id := c.Param("id")
	existing, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Pasien tidak ditemukan")
		return
	}

	var req createPasienRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	existing.NIK = req.NIK
	existing.NamaPasien = req.NamaPasien
	existing.JenisKelamin = req.JenisKelamin
	existing.TanggalLahir = req.TanggalLahir
	existing.Alamat = req.Alamat
	existing.NoHp = req.NoHp
	existing.GolonganDarah = req.GolonganDarah
	existing.Email = req.Email

	if err := h.repo.Update(existing); err != nil {
		log.Printf("[PasienHandler.Update] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengupdate data pasien: "+err.Error())
		return
	}
	JSONSuccess(c, http.StatusOK, "Pasien berhasil diupdate", existing)
}

func (h *PasienHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.repo.FindByID(id); err != nil {
		JSONError(c, http.StatusNotFound, "Pasien tidak ditemukan")
		return
	}
	if err := h.repo.Delete(id); err != nil {
		log.Printf("[PasienHandler.Delete] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menghapus pasien")
		return
	}
	JSONSuccess(c, http.StatusOK, "Pasien berhasil dihapus", nil)
}

// AssignKamar handles PATCH /api/pasien/:id/kamar — inpatient room allocation.
func (h *PasienHandler) AssignKamar(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.repo.FindByID(id); err != nil {
		JSONError(c, http.StatusNotFound, "Pasien tidak ditemukan")
		return
	}

	var req struct {
		IDKamar *string `json:"id_kamar"` // null = release room
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid")
		return
	}

	if err := h.repo.AssignKamar(id, req.IDKamar); err != nil {
		log.Printf("[PasienHandler.AssignKamar] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengalokasikan kamar")
		return
	}
	JSONSuccess(c, http.StatusOK, "Alokasi kamar berhasil diupdate", nil)
}
