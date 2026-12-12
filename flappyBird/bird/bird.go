package bird

import (
	"MiniGames/interfaceSettings"

	"github.com/JeremyBelleIsle/gameutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Bird struct {
	x, y, vy float64
	angle    float64
	img      *ebiten.Image
}

func New() Bird {
	return Bird{
		x:   100,
		y:   interfaceSettings.ScreenHeight / 2,
		vy:  1,
		img: gameutil.LoadImage("flappyBird/bird/bird.png"),
	}
}

func (b *Bird) Move() {
	b.vy += .35

	b.y += b.vy

	spinSpeed := b.vy / 75
	if b.angle < .5-spinSpeed && b.angle > -.5-spinSpeed {
		b.angle += spinSpeed
	}
}

func (b *Bird) Input() {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		b.vy = -6.7
	}
}

func (b Bird) Draw(screen *ebiten.Image) {
	scale := .05

	w, h := b.img.Bounds().Dx(), b.img.Bounds().Dy()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(w)/2, -float64(h)/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Rotate(b.angle)
	op.GeoM.Translate(b.x, b.y)
	screen.DrawImage(b.img, op)
}
