package engine

import "github.com/hajimehoshi/ebiten/v2"

type shell struct {
	drawer Drawer
}

func (s *shell) Update() error {
	return nil
}

func (s *shell) Draw(screen *ebiten.Image) {
	s.drawer.Draw(screen)
}

func (s *shell) Layout(windowWidth, windowHeight int) (int, int) {
	return windowWidth, windowHeight
}
