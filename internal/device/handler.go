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

// Create godoc
// @Summary Create a device
// @Description Creates a new device with a generated UUID and creation timestamp.
// @Tags Devices
// @Accept json
// @Produce json
// @Param device body CreateDeviceRequest true "Device information"
// @Success 201 {object} Device
// @Header 201 {string} Location "URL of the created device"
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /devices [post]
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

// GetByID godoc
// @Summary Get a device by ID
// @Description Returns a single device using its UUID.
// @Tags Devices
// @Produce json
// @Param id path string true "Device UUID" Format(uuid)
// @Success 200 {object} Device
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /devices/{id} [get]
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

// GetAll godoc
// @Summary List devices
// @Description Returns all devices with optional filtering by brand and state. Both filters can be combined.
// @Tags Devices
// @Produce json
// @Param brand query string false "Filter by brand (case-sensitive)"
// @Param state query string false "Filter by state" Enums(available,in-use,inactive)
// @Success 200 {array} Device
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /devices [get]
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

// Update godoc
// @Summary Fully update a device
// @Description Updates the name, brand and state of an existing device. All three fields are required.
// @Description Device ID and creation time cannot be modified.
// @Description Name and brand cannot change if the device is currently in use.
// @Tags Devices
// @Accept json
// @Produce json
// @Param id path string true "Device UUID" Format(uuid)
// @Param device body UpdateDeviceRequest true "Updated device information"
// @Success 200 {object} Device
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /devices/{id} [put]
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

// PartialUpdate godoc
// @Summary Partially update a device
// @Description Updates only the supplied non-null fields. At least one field is required.
// @Description Device ID and creation time cannot be modified.
// @Description Name and brand cannot change if the device is currently in use.
// @Description A successful state change publishes a notification after database persistence.
// @Tags Devices
// @Accept json
// @Produce json
// @Param id path string true "Device UUID" Format(uuid)
// @Param device body PatchDeviceRequest true "Fields to update"
// @Success 200 {object} Device
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /devices/{id} [patch]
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

// Delete godoc
// @Summary Delete a device
// @Description Deletes an existing device. Devices currently in use cannot be deleted.
// @Tags Devices
// @Param id path string true "Device UUID" Format(uuid)
// @Success 204 "Device deleted successfully"
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /devices/{id} [delete]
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
