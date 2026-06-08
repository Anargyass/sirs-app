package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/FpSbd/rs-be/models"
	"github.com/FpSbd/rs-be/repository"
)

// ObatHandler handles HTTP requests for the OBAT resource.
type ObatHandler struct {
	repo repository.ObatRepository
}

// NewObatHandler constructs an ObatHandler.
func NewObatHandler(repo repository.ObatRepository) *ObatHandler {
	return &ObatHandler{repo: repo}
}

func (h *ObatHandler) List(c *gin.Context) {
	obats, err := h.repo.FindAll()
	if err != nil {
		log.Printf("[ObatHandler.List] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data obat")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data obat berhasil diambil", obats)
}

func (h *ObatHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	obat, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Obat tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data obat berhasil diambil", obat)
}

type createObatRequest struct {
	NamaObat       string  `json:"nama_obat"        binding:"required"`
	Kategori       string  `json:"kategori"         binding:"required"`
	Stok           int     `json:"stok"             binding:"min=0"`
	Satuan         string  `json:"satuan"           binding:"required"`
	Harga          float64 `json:"harga"            binding:"min=0"`
	TanggalExpired string  `json:"tanggal_expired"  binding:"required"`
}

func (h *ObatHandler) Create(c *gin.Context) {
	var req createObatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	obat := &models.Obat{
		IDObat:         uuid.New().String(),
		NamaObat:       req.NamaObat,
		Kategori:       req.Kategori,
		Stok:           req.Stok,
		Satuan:         req.Satuan,
		Harga:          req.Harga,
		TanggalExpired: req.TanggalExpired,
	}

	if err := h.repo.Create(obat); err != nil {
		log.Printf("[ObatHandler.Create] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal membuat data obat")
		return
	}
	JSONSuccess(c, http.StatusCreated, "Obat berhasil dibuat", obat)
}

func (h *ObatHandler) Update(c *gin.Context) {
	id := c.Param("id")
	existing, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Obat tidak ditemukan")
		return
	}

	var req createObatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error())
		return
	}

	existing.NamaObat = req.NamaObat
	existing.Kategori = req.Kategori
	existing.Stok = req.Stok
	existing.Satuan = req.Satuan
	existing.Harga = req.Harga
	existing.TanggalExpired = req.TanggalExpired

	if err := h.repo.Update(existing); err != nil {
		log.Printf("[ObatHandler.Update] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengupdate data obat")
		return
	}
	JSONSuccess(c, http.StatusOK, "Obat berhasil diupdate", existing)
}

func (h *ObatHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.repo.FindByID(id); err != nil {
		JSONError(c, http.StatusNotFound, "Obat tidak ditemukan")
		return
	}
	if err := h.repo.Delete(id); err != nil {
		log.Printf("[ObatHandler.Delete] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menghapus obat")
		return
	}
	JSONSuccess(c, http.StatusOK, "Obat berhasil dihapus", nil)
}
