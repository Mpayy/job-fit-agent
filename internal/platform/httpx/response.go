package httpx

import (
	"github.com/gin-gonic/gin"
)

// Meta menyimpan informasi paginasi untuk respons daftar.
type Meta struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

// ErrorDetail merepresentasikan objek error sesuai kontrak API.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Success mengirim respons sukses standar {"data": ...}.
func Success(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{
		"data": data,
	})
}

// SuccessList mengirim respons daftar dengan metadata paginasi {"data": ..., "meta": ...}.
func SuccessList(c *gin.Context, status int, data any, meta Meta) {
	c.JSON(status, gin.H{
		"data": data,
		"meta": meta,
	})
}

// Error mengirim respons error terstruktur {"error": {"code": ..., "message": ...}}.
func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{
		"error": ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
