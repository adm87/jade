package engine

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// Run validates cfg, applies it to the window and runs the game loop until the game ends.
// It must be called from the main goroutine.
func Run(cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	setupEbitengine(cfg.Ebitengine)
	return ebiten.RunGame(&shell{})
}

func setupEbitengine(cfg EbitengineConfig) {
	ebiten.SetWindowSize(cfg.Window.Width, cfg.Window.Height)
	ebiten.SetWindowTitle(cfg.Title)
	ebiten.SetFullscreen(cfg.Fullscreen)
}
