package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// SanitizeJSON trims all string fields in request body
func SanitizeJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		// hanya sanitize untuk JSON request
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			var body map[string]interface{}

			if err := c.ShouldBindJSON(&body); err == nil {
				for k, v := range body {
					if str, ok := v.(string); ok {
						body[k] = strings.TrimSpace(str)
					}
				}

				// simpan kembali ke context
				c.Set("sanitizedBody", body)
			}
		}
		c.Next()
	}
}
