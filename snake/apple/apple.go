package apple

import (
	"MiniGames/interfaceSettings"
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Apple struct {
	X, Y, R float64
	clr     color.RGBA
}

func New() Apple {
	r := 15.0
	neonClr := color.RGBA{0, 255, 255, 255}

	return Apple{
		X:   float64(rand.Intn(interfaceSettings.ScreenWidth-int(r))) + r,
		Y:   float64(rand.Intn(interfaceSettings.ScreenHeight-int(r))) + r,
		R:   r,
		clr: neonClr,
	}
}

func (a Apple) Draw(screen *ebiten.Image) {
	vector.DrawFilledCircle(screen, float32(a.X), float32(a.Y), float32(a.R), a.clr, true)
}
