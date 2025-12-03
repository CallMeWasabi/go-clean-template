package servererr

import (
	"errors"
	"net/http"

	"github.com/CallMeWasabi/go-clean-template/internal/dto"
	"github.com/gin-gonic/gin"
)

func GinHTTPErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors[0].Err

			code := ErrorCodeInternalServerError
			httpStatus := code.HTTPStatus()
			message := err.Error()

			var serverErr *ServerError
			if errors.As(err, &serverErr) {
				code = serverErr.Code
				httpStatus = code.HTTPStatus()
				message = serverErr.Message
			} else {
				if c.Writer.Written() {
					return
				}

				switch c.Writer.Status() {
				case http.StatusBadRequest:
					code = ErrorCodeBadRequest
					message = "Bad request"
				case http.StatusUnauthorized:
					code = ErrorCodeUnauthorized
					message = "Unauthorized"
				case http.StatusForbidden:
					code = ErrorCodeForbidden
					message = "Forbidden"
				case http.StatusNotFound:
					code = ErrorCodeNotFound
					message = "Route not found"
				default:
					httpStatus = c.Writer.Status()
				}
			}

			c.AbortWithStatusJSON(httpStatus, dto.ErrorResponse{
				Code:    code.String(),
				Message: message,
			})
		}
	}
}
