package config

import (
	"bytes"
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"

	"github.com/adm87/jade/pkg/engine"
)

// Config represents the configuration for the game.
type Config struct {
	Engine engine.Config `yaml:"engine"`
}

// Validate validates the configuration and returns an error if any validation fails.
func (c Config) Validate() error {
	return c.Engine.Validate()
}

// LoadConfig loads the configuration from the specified file system and path into the provided cfg.
func LoadConfig[T engine.Validator](fsys fs.FS, path string, cfg T) error {
	raw, err := fs.ReadFile(fsys, path)
	if err != nil {
		return err
	}

	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return fmt.Errorf("load config %q: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("load config %q: %w", path, err)
	}
	return nil
}
