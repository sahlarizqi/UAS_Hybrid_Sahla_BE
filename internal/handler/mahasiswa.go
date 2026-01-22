package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-mahasiswa-api/internal/db"
	"go-mahasiswa-api/internal/models"
)

/*
========================
DTO
========================
*/
type CreateMahasiswaReq struct {
	NIM          string `json:"nim" binding:"required"`
	Nama         string `json:"nama" binding:"required"`
	ProgramStudi string `json:"program_studi" binding:"required"`
	Angkatan     int    `json:"angkatan" binding:"required"`
}

type UpdateMahasiswaReq = CreateMahasiswaReq

/*
========================
ROUTES
========================
*/
func RegisterMahasiswaRoutes(r *gin.Engine) {
	api := r.Group("/mahasiswas")

	// ========================
	// GET LIST (PAGINATION)
	// ========================
	api.GET("", func(c *gin.Context) {
		page, limit, offset := getPagination(c)

		var list []models.Mahasiswa
		var total int64

		// count total
		if err := db.DB.Model(&models.Mahasiswa{}).Count(&total).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB error"})
			return
		}

		// fetch data
		if err := db.DB.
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
			"meta": gin.H{
				"page":        page,
				"limit":       limit,
				"total":       total,
				"total_pages": totalPages,
			},
		})
	})

	// ========================
	// GET DETAIL
	// ========================
	api.GET("/:id", func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
			return
		}

		var m models.Mahasiswa
		if err := db.DB.First(&m, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": m})
	})

	// ========================
	// CREATE
	// ========================
	api.POST("", func(c *gin.Context) {
		var req CreateMahasiswaReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
			return
		}

		var exist models.Mahasiswa
		if err := db.DB.Where("nim = ?", req.NIM).First(&exist).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "NIM sudah terdaftar"})
			return
		}

		m := models.Mahasiswa{
			NIM:          req.NIM,
			Nama:         req.Nama,
			ProgramStudi: req.ProgramStudi,
			Angkatan:     req.Angkatan,
		}

		if err := db.DB.Create(&m).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"data": m})
	})

	// ========================
	// UPDATE
	// ========================
	api.PUT("/:id", func(c *gin.Context) {
		id, ok := parseID(c.Param("id"))
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
			return
		}

		var req UpdateMahasiswaReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
			return
		}

		var m models.Mahasiswa
		if err := db.DB.First(&m, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
			return
		}

		var dup models.Mahasiswa
		if err := db.DB.
			Where("nim = ? AND id <> ?", req.NIM, id).
			First(&dup).Error; err == nil {

			c.JSON(http.StatusConflict, gin.H{"error": "NIM sudah digunakan"})
			return
		}

		m.NIM = req.NIM
		m.Nama = req.Nama
		m.ProgramStudi = req.ProgramStudi
		m.Angkatan = req.Angkatan

		if err := db.DB.Save(&m).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengubah"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": m})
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

		if err := db.DB.Delete(&models.Mahasiswa{}, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
	})
}

/*
========================
HELPER
========================
*/

func getPagination(c *gin.Context) (page int, limit int, offset int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ = strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset = (page - 1) * limit
	return
}

func parseID(s string) (int, bool) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
