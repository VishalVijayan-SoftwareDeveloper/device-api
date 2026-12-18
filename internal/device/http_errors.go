package device

import (
	"errors"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error" example:"device not found"`
}

func respondError(c *gin.Context, logger *slog.Logger, err error) {

	switch {
	case errors.Is(err, ErrDeviceNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case errors.Is(err, ErrDeviceInUse):
		c.JSON(http.StatusConflict, ErrorResponse{
			Error: err.Error(),
		})

	case errors.Is(err, ErrInvalidName),
		errors.Is(err, ErrInvalidBrand),
		errors.Is(err, ErrInvalidState),
		errors.Is(err, ErrEmptyUpdate):

		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})

	default:
		logger.Error(
			"unexpected request error",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "internal server error",
		})
	}
}
