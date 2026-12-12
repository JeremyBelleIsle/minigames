package player

import (
	"MiniGames/interfaceSettings"
	"MiniGames/snake/apple"
	"image/color"
	"slices"

	"github.com/JeremyBelleIsle/gameutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type direction int

const (
	left direction = iota
	right
	up
	down
)

type Player struct {
	Head         head
	bodyParts    []bodyPart
	nextBodyPart bodyPart
	Lenght       int
}

type head struct {
	x, y, r, speed float64
	dir            direction
	cooX, cooY     []float64
	clr            color.RGBA
	popIdx         int
	dePopIdx       int
}

type bodyPart struct {
	x, y, r, speed float64
	clr            color.RGBA
}

func NewHead() head {
	r := 22.0

	return head{
		x:     (interfaceSettings.ScreenWidth / 2) - (r / 2),
		y:     (interfaceSettings.ScreenHeight / 2) - (r / 2),
		r:     r,
		speed: 3,
		clr:   color.RGBA{255, 16, 240, 255},
	}
}

func (player *Player) newCircle(bodyParts []bodyPart) {
	var last bodyPart
	var x, y float64
	var speed = player.Head.speed
	if len(bodyParts) > 0 {
		last = bodyParts[len(bodyParts)-1]
		x = last.x
		y = last.y
	} else {
		x = player.Head.x
		y = player.Head.y
	}

	player.Head.popIdx = 0

	player.nextBodyPart = last

	player.bodyParts = append(player.bodyParts, bodyPart{
		x:     x,
		y:     y,
		r:     player.Head.r - 3,
		speed: speed,
		clr:   color.RGBA{200, player.Head.clr.G, player.Head.clr.B, player.Head.clr.A},
	})
}

func (p *Player) ChangeDirection() {
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		p.Head.dir = left
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		p.Head.dir = right
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		p.Head.dir = up
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		p.Head.dir = down
	}
}

func (player *Player) RefreshCoordinates() {
	player.Head.cooX = append(player.Head.cooX, player.Head.x)
	player.Head.cooY = append(player.Head.cooY, player.Head.y)

	gap := int(player.Head.r * 2 / player.Head.speed)
	max := (player.Lenght+1)*gap + 1

	if len(player.Head.cooX) > max {
		player.Head.cooX = slices.Delete(player.Head.cooX, 0, 1)
	}

	if len(player.Head.cooY) > max {
		player.Head.cooY = slices.Delete(player.Head.cooY, 0, 1)
	}
}

func (head *head) MoveHead() {
	switch head.dir {
	case left:
		head.x -= head.speed
	case right:
		head.x += head.speed
	case up:
		head.y -= head.speed
	case down:
		head.y += head.speed
	}
}

func (player *Player) MoveBody() {
	gap := int(player.Head.r * 2 / player.Head.speed)

	for i := range player.bodyParts {
		idx := len(player.Head.cooX) - 1 - (i+1)*gap
		if idx < 0 {
			continue // pas encore assez d'historique
		}
		player.bodyParts[i].x = player.Head.cooX[idx]
		player.bodyParts[i].y = player.Head.cooY[idx]
	}
}

func (p *Player) IsOver() bool {
	if p.Head.x+p.Head.r > interfaceSettings.ScreenWidth {
		return true
	} else if p.Head.x-p.Head.r < 0 {
		return true
	} else if p.Head.y+p.Head.r > interfaceSettings.ScreenHeight {
		return true
	} else if p.Head.y-p.Head.r < 0 {
		return true
	}

	for i, bp := range p.bodyParts {
		if i < 2 {
			continue
		}

		if gameutil.CircleCollision(p.Head.x, p.Head.y, p.Head.r, bp.x, bp.y, bp.r) {
			return true
		}
	}

	return false
}

func (player *Player) PopBodyParts() {
	if player.Head.dePopIdx >= len(player.bodyParts) {
		return
	}

	player.Head.popIdx++
	if player.Head.popIdx >= 10 {
		if player.Head.popIdx == 10 {
			player.Head.dePopIdx = 0
		}

		player.Head.dePopIdx++
	}

	for i := range player.bodyParts {
		bp := &player.bodyParts[i]

		if player.Head.dePopIdx == i {
			bp.r = player.Head.r - 3
		}

		if player.Head.popIdx == i {
			bp.r += 10
		}
	}
}

func (p *Player) TouchApple(appleV *apple.Apple) {
	if gameutil.CircleCollision(appleV.X, appleV.Y, appleV.R, p.Head.x, p.Head.y, p.Head.r) {
		*appleV = apple.New()
		p.newCircle(p.bodyParts)
		p.Lenght++
	}
}

func (p Player) Draw(screen *ebiten.Image) {
	vector.DrawFilledCircle(screen, float32(p.Head.x), float32(p.Head.y), float32(p.Head.r), p.Head.clr, true)

	for _, bp := range p.bodyParts {
		vector.DrawFilledCircle(screen, float32(bp.x), float32(bp.y), float32(bp.r), bp.clr, true)
	}
}
