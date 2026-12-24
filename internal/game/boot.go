package game

import (
	"bytes"
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"

	"github.com/adm87/jade/content"
	"github.com/adm87/jade/internal/game/config"
	"github.com/adm87/jade/pkg/engine"
	"github.com/adm87/jade/pkg/resources"
)

const configPath = "configs/game.yaml"

// Parameters provides getters for the game's boot parameters.
type Parameters interface {
	Root() string // The game's root directory
}

// Boot starts the game engine with the given parameters.
func Boot(params Parameters) error {
	src, err := mountContentSource(params.Root())
	if err != nil {
		return err
	}

	cfg, err := loadGameConfig(src)
	if err != nil {
		return err
	}

	return engine.Run(cfg.Engine)
}

func mountContentSource(root string) (fs.FS, error) {
	var src resources.Source

	if err := content.MountEmbeddedFS(&src); err != nil {
		return nil, err
	}
	if err := content.MountAssetsFS(&src, root); err != nil {
		return nil, err
	}

	return &src, nil
}

func loadGameConfig(fsys fs.FS) (*config.Config, error) {
	var cfg config.Config

	raw, err := fs.ReadFile(fsys, configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("load config %q: %w", configPath, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("load config %q: %w", configPath, err)
	}
	return &cfg, nil
}
