package engine

import "github.com/hajimehoshi/ebiten/v2"

type options struct {
	drawer Drawer
}

// Option is a function that modifies the options for the engine.
type Option func(*options)

// WithDrawer sets the Drawer for the engine. It panics if the drawer is nil.
func WithDrawer(drawer Drawer) Option {
	return func(o *options) {
		if drawer != nil {
			o.drawer = drawer
		}
	}
}

func defaultOptions() *options {
	return &options{
		drawer: DrawerFunc(func(_ *ebiten.Image) {}),
	}
}
