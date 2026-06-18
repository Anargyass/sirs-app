package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/FpSbd/rs-be/repository"
)

// PembayaranHandler handles HTTP requests for the PEMBAYARAN resource.
type PembayaranHandler struct {
	repo repository.PembayaranRepository
}

// NewPembayaranHandler constructs a PembayaranHandler.
func NewPembayaranHandler(repo repository.PembayaranRepository) *PembayaranHandler {
	return &PembayaranHandler{repo: repo}
}

func (h *PembayaranHandler) List(c *gin.Context) {
	items, err := h.repo.FindAll()
	if err != nil {
		log.Printf("[PembayaranHandler.List] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pembayaran")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pembayaran berhasil diambil", items)
}

func (h *PembayaranHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	item, err := h.repo.FindByID(id)
	if err != nil {
		JSONError(c, http.StatusNotFound, "Pembayaran tidak ditemukan")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pembayaran berhasil diambil", item)
}

func (h *PembayaranHandler) ListByPasien(c *gin.Context) {
	idPasien := c.Param("id_pasien")
	items, err := h.repo.FindByPasienID(idPasien)
	if err != nil {
		log.Printf("[PembayaranHandler.ListByPasien] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal mengambil data pembayaran")
		return
	}
	JSONSuccess(c, http.StatusOK, "Data pembayaran berhasil diambil", items)
}

// Settle handles PUT /api/pembayaran/:id/bayar — marks payment as Lunas.
func (h *PembayaranHandler) Settle(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		MetodePembayaran string `json:"metode_pembayaran" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Metode pembayaran wajib diisi")
		return
	}

	if err := h.repo.Settle(id, req.MetodePembayaran); err != nil {
		log.Printf("[PembayaranHandler.Settle] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menyelesaikan pembayaran")
		return
	}
	JSONSuccess(c, http.StatusOK, "Pembayaran berhasil dilunasi", nil)
}

// AddBiayaKamar handles POST /api/pembayaran/:id/rawat-inap — Admin manually adds room fee based on days stayed.
func (h *PembayaranHandler) AddBiayaKamar(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		LamaRawatHari int `json:"lama_rawat_hari" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: lama rawat hari harus diisi")
		return
	}

	tambahan, err := h.repo.AddBiayaKamar(id, req.LamaRawatHari)
	if err != nil {
		log.Printf("[PembayaranHandler.AddBiayaKamar] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menambahkan biaya kamar: "+err.Error())
		return
	}

	JSONSuccess(c, http.StatusOK, "Biaya kamar berhasil ditambahkan ke tagihan", gin.H{
		"tambahan_biaya": tambahan,
	})
}

// AddTipDokter handles POST /api/pembayaran/:id/tip-dokter — Admin manually adds tip or extra fee for the doctor.
func (h *PembayaranHandler) AddTipDokter(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		NominalTip float64 `json:"nominal_tip" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		JSONError(c, http.StatusBadRequest, "Data tidak valid: nominal tip harus diisi dengan benar")
		return
	}

	if err := h.repo.AddTipDokter(id, req.NominalTip); err != nil {
		log.Printf("[PembayaranHandler.AddTipDokter] error: %v", err)
		JSONError(c, http.StatusInternalServerError, "Gagal menambahkan tip dokter: "+err.Error())
		return
	}

	JSONSuccess(c, http.StatusOK, "Tip dokter berhasil ditambahkan ke tagihan", nil)
}
