package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "github.com/greenbotz/android-lab/pkg/errors"
)

// ErrorResponse is the canonical error shape returned by all endpoints.
type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}

// respond translates any error (AppError or generic) into an HTTP response.
func respond(c *gin.Context, err error) {
	if appErr, ok := apperrors.AsAppError(err); ok {
		c.JSON(appErr.HTTPStatus(), ErrorResponse{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Detail:  appErr.Detail,
		})
		return
	}
	c.JSON(http.StatusInternalServerError, ErrorResponse{
		Code:    string(apperrors.CodeInternal),
		Message: err.Error(),
	})
}
