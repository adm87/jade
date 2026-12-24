package engine

import "fmt"

// Validator is an interface that defines a method for validating configuration.
type Validator interface {
	Validate() error
}

// ConfigError reports a config field with an invalid value.
type ConfigError struct {
	Field  string
	Reason string
}

// Error returns the error message for the ConfigError.
func (e *ConfigError) Error() string {
	return "invalid config: " + e.Field + ": " + e.Reason
}

// Config represents the configuration for the game engine.
type Config struct {
	Ebitengine EbitengineConfig `yaml:"ebitengine"`
}

// Validate validates the Config and returns an error if any validation fails.
// Validation errors are a *ConfigError.
func (c Config) Validate() error {
	return c.Ebitengine.Validate()
}

// EbitengineConfig represents the configuration for the Ebitengine game engine.
type EbitengineConfig struct {
	Title      string                 `yaml:"title"`
	Fullscreen bool                   `yaml:"fullscreen"`
	Window     EbitengineWindowConfig `yaml:"window"`
}

// Validate validates the EbitengineConfig and returns an error if any validation fails.
// Validation errors are a *ConfigError.
func (c EbitengineConfig) Validate() error {
	return c.Window.Validate()
}

// EbitengineWindowConfig represents the configuration for the Ebitengine game window.
type EbitengineWindowConfig struct {
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

// Validate validates the EbitengineWindowConfig and returns an error if any validation fails.
// Validation errors are a *ConfigError.
func (c EbitengineWindowConfig) Validate() error {
	if c.Width <= 0 {
		return &ConfigError{Field: "window.width", Reason: fmt.Sprintf("must be greater than 0, got %d", c.Width)}
	}
	if c.Height <= 0 {
		return &ConfigError{Field: "window.height", Reason: fmt.Sprintf("must be greater than 0, got %d", c.Height)}
	}
	return nil
}
