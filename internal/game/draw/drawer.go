package draw

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Drawer struct {
}

func (d *Drawer) Draw(target *ebiten.Image) {
	ebitenutil.DebugPrint(target, "Hello, World!")
}
