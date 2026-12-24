package config

import "github.com/adm87/jade/pkg/engine"

// Config represents the configuration for the game.
type Config struct {
	Engine engine.Config `yaml:"engine"`
}

// Validate validates the configuration and returns an error if any validation fails.
func (c Config) Validate() error {
	return c.Engine.Validate()
}
