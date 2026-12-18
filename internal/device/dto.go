package device

type CreateDeviceRequest struct {
	Name  string `json:"name" binding:"required,max=255" example:"Router 001"`
	Brand string `json:"brand" binding:"required,max=255" example:"Cisco"`
	State State  `json:"state" binding:"required" enums:"available,in-use,inactive" example:"available"`
}

type UpdateDeviceRequest struct {
	Name  string `json:"name" binding:"required,max=255" example:"Router 002"`
	Brand string `json:"brand" binding:"required,max=255" example:"Cisco"`
	State State  `json:"state" binding:"required" enums:"available,in-use,inactive" example:"inactive"`
}

type PatchDeviceRequest struct {
	Name  *string `json:"name" binding:"omitempty,max=255" example:"Updated Router"`
	Brand *string `json:"brand" binding:"omitempty,max=255" example:"TP-Link"`
	State *State  `json:"state" enums:"available,in-use,inactive" example:"in-use"`
}

type DeviceFilter struct {
	Brand *string
	State *State
}
