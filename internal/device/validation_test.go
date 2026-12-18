package device

import "testing"

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid name", "Device1", nil},
		{"empty name", "", ErrInvalidName},
		{"name with only spaces", "   ", ErrInvalidName},
		{"name too long", string(make([]rune, 256)), ErrInvalidName},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateName(tt.input)
			if err != tt.wantErr {
				t.Errorf("validateName(%q) = %v; want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidBrand(t *testing.T) {

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid brand", "Cisco", nil},
		{"empty brand", "", ErrInvalidBrand},
		{"brand with only spaces", "   ", ErrInvalidBrand},
		{"brand too long", string(make([]rune, 256)), ErrInvalidBrand},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateBrand(tt.input)
			if err != tt.wantErr {
				t.Errorf("validateBrand(%q) = %v; want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestValidateState(t *testing.T) {
	tests := []struct {
		name    string
		input   State
		wantErr error
	}{
		{"available", StateAvailable, nil},
		{"in-use", StateInUse, nil},
		{"inactive", StateInactive, nil},
		{"invalid state", State("unknown"), ErrInvalidState},
		{"empty state", State(""), ErrInvalidState},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateState(tt.input)
			if err != tt.wantErr {
				t.Errorf("validateState(%v) = %v; want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}
