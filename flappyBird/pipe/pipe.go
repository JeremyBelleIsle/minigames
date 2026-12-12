package pipe

import (
	"MiniGames/interfaceSettings"
	"image/color"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Pipe struct {
	x, y, w, h float64
	speed      float64
	clr        color.RGBA
}

func New() (Pipe, Pipe) {
	w := 100.0
	h := float64(rand.Intn(interfaceSettings.ScreenHeight-200) + 100)
	gap := 100.0
	clr := color.RGBA{57, 255, 20, 255}
	return Pipe{
			x:     interfaceSettings.ScreenWidth,
			y:     0,
			w:     w,
			h:     h,
			speed: 8,
			clr:   clr,
		}, Pipe{
			x:     interfaceSettings.ScreenWidth,
			y:     h + gap,
			w:     w,
			h:     interfaceSettings.ScreenHeight - (h + gap),
			speed: 8,
			clr:   clr,
		}
}

func (p *Pipe) Move() {
	p.x -= p.speed
}

func (p Pipe) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, float32(p.x), float32(p.y), float32(p.w), float32(p.h), p.clr, true)
}
