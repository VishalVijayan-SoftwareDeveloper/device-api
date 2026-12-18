package device

import (
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net/http"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}

}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {

	devices := router.Group("/devices")

	devices.POST("", h.CreateDevice)
	devices.GET("/:id", h.GetDeviceByID)
	devices.GET("", h.GetAllDevices)
	devices.PUT("/:id", h.UpdateDevice)
	devices.PATCH("/:id", h.PartialUpdate)
	devices.DELETE("/:id", h.DeleteDevice)
}

func (h *Handler) CreateDevice(c *gin.Context) {
	var req CreateDeviceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	d, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	c.Header("Location", "/api/v1/devices/"+d.ID.String())
	c.JSON(http.StatusCreated, d)
}

func (h *Handler) GetDeviceByID(c *gin.Context) {
	id, ok := parseDeviceID(c)
	if !ok {
		return
	}

	d, err := h.service.GetByID(c.Request.Context(), id)

	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	c.JSON(http.StatusOK, d)
}

func (h *Handler) GetAllDevices(c *gin.Context) {
	filter := DeviceFilter{}

	if brand, exists := c.GetQuery("brand"); exists {
		filter.Brand = &brand
	}

	if state, exists := c.GetQuery("state"); exists {
		deviceState := State(state)
		filter.State = &deviceState
	}

	devices, err := h.service.GetAll(c.Request.Context(), filter)

	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	c.JSON(http.StatusOK, devices)
}

func (h *Handler) UpdateDevice(c *gin.Context) {
	id, ok := parseDeviceID(c)
	if !ok {
		return
	}

	var req UpdateDeviceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	d, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	c.JSON(http.StatusOK, d)
}

func (h *Handler) PartialUpdate(c *gin.Context) {
	id, ok := parseDeviceID(c)
	if !ok {
		return
	}

	var req PatchDeviceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
		})
		return
	}

	d, err := h.service.PartialUpdate(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	c.JSON(http.StatusOK, d)
}

func (h *Handler) DeleteDevice(c *gin.Context) {
	id, ok := parseDeviceID(c)
	if !ok {
		return
	}

	err := h.service.Delete(c.Request.Context(), id)
	if err != nil {
		respondError(c, h.logger, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func decodeJSON(c *gin.Context, dst any) error {
	const maxBodySize = 1 << 20 // 1 MiB

	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxBodySize,
	)

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	// Ensure the request contains only one JSON value.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New(
			"request must contain a single JSON object",
		)
	}

	return nil
}

func respondDecodeError(c *gin.Context, err error) {
	var sizeErr *http.MaxBytesError

	if errors.As(err, &sizeErr) {
		c.JSON(http.StatusRequestEntityTooLarge, ErrorResponse{
			Error: "request body too large",
		})
		return
	}

	c.JSON(http.StatusBadRequest, ErrorResponse{
		Error: "invalid JSON request: " + err.Error(),
	})
}

func parseDeviceID(
	c *gin.Context,
) (uuid.UUID, bool) {

	id, err := uuid.Parse(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "invalid device ID",
		})

		return uuid.Nil, false
	}

	return id, true
}
