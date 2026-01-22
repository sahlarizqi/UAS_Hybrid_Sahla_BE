package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-mahasiswa-api/internal/db"
	"go-mahasiswa-api/internal/models"
)

/*
========================
DTO (Request Payload)
========================
*/
type CreateNilaiMahasiswaReq struct {
	MahasiswaID uint    `json:"mahasiswa_id" binding:"required"`
	MataKuliah  string  `json:"mata_kuliah" binding:"required"`
	NilaiAkhir  float64 `json:"nilai_akhir" binding:"required"`
	Grade       string  `json:"grade" binding:"required"`
}

type UpdateNilaiMahasiswaReq = CreateNilaiMahasiswaReq

/*
========================
ROUTES
========================
*/
func RegisterNilaiMahasiswaRoutes(r *gin.Engine) {
	api := r.Group("/nilai-mahasiswas")

	// ========================
	// GET LIST (PAGINATION + FILTER mahasiswa_id)
	// ========================
	api.GET("", func(c *gin.Context) {
		page, limit, offset := getPagination(c)
		mahasiswaID := c.Query("mahasiswa_id")

		var (
			list  []models.NilaiMahasiswa
			total int64
		)

		query := db.DB.Model(&models.NilaiMahasiswa{})

		if mahasiswaID != "" {
			query = query.Where("mahasiswa_id = ?", mahasiswaID)
		}

		if err := query.Count(&total).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}

		if err := query.
			Preload("Mahasiswa").
			Order("id DESC").
			Limit(limit).
			Offset(offset).
			Find(&list).Error; err != nil {

			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}

		totalPages := int((total + int64(limit) - 1) / int64(limit))

		c.JSON(http.StatusOK, gin.H{
			"data": list,
			"pagination": gin.H{
				"page":        page,
				"limit":       limit,
				"total":       total,
				"total_pages": totalPages,
			},
		})
	})

	// ========================
	// GET DETAIL BY ID
	// ========================
	api.GET("/:id", func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
			return
		}

		var n models.NilaiMahasiswa
		if err := db.DB.
			Preload("Mahasiswa").
			First(&n, id).Error; err != nil {

			c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": n})
	})

	// ========================
	// POST CREATE
	// ========================
	api.POST("", func(c *gin.Context) {
		var req CreateNilaiMahasiswaReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
			return
		}

		// cek mahasiswa exists
		var m models.Mahasiswa
		if err := db.DB.First(&m, req.MahasiswaID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Mahasiswa tidak ditemukan"})
			return
		}

		n := models.NilaiMahasiswa{
			MahasiswaID: req.MahasiswaID,
			MataKuliah:  req.MataKuliah,
			NilaiAkhir:  req.NilaiAkhir,
			Grade:       req.Grade,
		}

		if err := db.DB.Create(&n).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"data": n})
	})

	// ========================
	// PUT UPDATE
	// ========================
	api.PUT("/:id", func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
			return
		}

		var req UpdateNilaiMahasiswaReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
			return
		}

		var n models.NilaiMahasiswa
		if err := db.DB.First(&n, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
			return
		}

		// cek mahasiswa exists
		var m models.Mahasiswa
		if err := db.DB.First(&m, req.MahasiswaID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Mahasiswa tidak ditemukan"})
			return
		}

		n.MahasiswaID = req.MahasiswaID
		n.MataKuliah = req.MataKuliah
		n.NilaiAkhir = req.NilaiAkhir
		n.Grade = req.Grade

		if err := db.DB.Save(&n).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengubah"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": n})
	})

	// ========================
	// DELETE
	// ========================
	api.DELETE("/:id", func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
			return
		}

		if err := db.DB.Delete(&models.NilaiMahasiswa{}, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
	})
}
