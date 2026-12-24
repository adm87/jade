package engine

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// Run validates cfg, applies it to the window and runs the game loop until the game ends.
// It must be called from the main goroutine.
func Run(cfg Config, opts ...Option) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	setupEbitengine(cfg.Ebitengine)
	return ebiten.RunGame(&shell{
		drawer: o.drawer,
	})
}

func setupEbitengine(cfg EbitengineConfig) {
	ebiten.SetWindowSize(cfg.Window.Width, cfg.Window.Height)
	ebiten.SetWindowTitle(cfg.Title)
	ebiten.SetFullscreen(cfg.Fullscreen)
}
