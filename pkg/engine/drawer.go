package engine

import "github.com/hajimehoshi/ebiten/v2"

// Drawer is an interface that defines a method for drawing on an ebiten.Image.
type Drawer interface {
	Draw(target *ebiten.Image)
}

// DrawerFunc is a function type that implements the Drawer interface.
type DrawerFunc func(target *ebiten.Image)

// Draw calls the DrawerFunc with the provided target ebiten.Image.
func (f DrawerFunc) Draw(target *ebiten.Image) {
	f(target)
}
