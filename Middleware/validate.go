package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

/*
====================
VALIDATE ID PARAM
====================
*/
func ValidateIDParam() gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)

		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "ID tidak valid",
			})
			c.Abort()
			return
		}

		c.Set("id", id)
		c.Next()
	}
}

/*
====================
VALIDATE PAGINATION
====================
*/
func ValidatePagination() gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 100 {
			limit = 10
		}

		offset := (page - 1) * limit

		c.Set("page", page)
		c.Set("limit", limit)
		c.Set("offset", offset)
		c.Next()
	}
}

/*
====================
VALIDATE REQUIRED BODY
====================
*/
func ValidateRequired(fields ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body map[string]interface{}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid"})
			c.Abort()
			return
		}

		for _, field := range fields {
			if val, ok := body[field]; !ok || val == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": field + " wajib diisi",
				})
				c.Abort()
				return
			}
		}

		c.Set("validatedBody", body)
		c.Next()
	}
}
