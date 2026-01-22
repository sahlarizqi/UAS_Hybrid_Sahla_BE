package routes

import (
	"go-mahasiswa-api/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterAll(r *gin.Engine) {
	handler.RegisterMahasiswaRoutes(r)
	// handler.RegisterUserRoutes(r)
	// handler.RegisterKRSRoutes(r)
}
