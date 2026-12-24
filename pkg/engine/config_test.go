package engine

import (
	"errors"
	"testing"
)

func TestWindowConfigValidate(t *testing.T) {
	tests := []struct {
		name   string
		field  string
		width  int
		height int
	}{
		{name: "valid", width: 800, height: 600},
		{name: "zero width", width: 0, height: 600, field: "window.width"},
		{name: "negative width", width: -1, height: 600, field: "window.width"},
		{name: "zero height", width: 800, height: 0, field: "window.height"},
		{name: "negative height", width: 800, height: -1, field: "window.height"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := EbitengineWindowConfig{Width: tt.width, Height: tt.height}.Validate()
			if tt.field == "" {
				if err != nil {
					t.Fatalf("Validate = %v, want nil", err)
				}
				return
			}

			var cerr *ConfigError
			if !errors.As(err, &cerr) {
				t.Fatalf("Validate = %v, want a *ConfigError", err)
			}
			if cerr.Field != tt.field {
				t.Errorf("Field = %q, want %q", cerr.Field, tt.field)
			}
		})
	}
}
