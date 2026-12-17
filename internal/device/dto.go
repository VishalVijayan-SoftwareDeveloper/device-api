package device

type CreateDeviceRequest struct {
	Name  string `json:"name" binding:"required,max=255"`
	Brand string `json:"brand" binding:"required,max=255"`
	State State  `json:"state" binding:"required"`
}

type UpdateDeviceRequest struct {
	Name  string `json:"name" binding:"required,max=255"`
	Brand string `json:"brand" binding:"required,max=255"`
	State State  `json:"state" binding:"required"`
}

type PatchDeviceRequest struct {
	Name  *string `json:"name" binding:"omitempty,max=255"`
	Brand *string `json:"brand" binding:"omitempty,max=255"`
	State *State  `json:"state"`
}

type DeviceFilter struct {
	Brand *string
	State *State
}
