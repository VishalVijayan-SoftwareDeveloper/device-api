package device

import "errors"

var (
	ErrDeviceNotFound = errors.New("device not found")

	ErrDeviceInUse = errors.New("device is in use")

	ErrInvalidState = errors.New("invalid device state")

	ErrInvalidName = errors.New("invalid device name")

	ErrInvalidBrand = errors.New("invalid device brand")

	ErrEmptyUpdate = errors.New("no fields provided for update")
)
