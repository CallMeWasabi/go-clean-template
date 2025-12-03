package serverres

import "github.com/gin-gonic/gin"

func BuildResponse(data any, message string) gin.H {
	return gin.H{
		"message": message,
		"data":    data,
	}
}

func Null() any {
	return nil
}
