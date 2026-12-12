package snake

import (
	"MiniGames/backToHomeButton"
	"MiniGames/interfaceSettings"
	"MiniGames/snake/apple"
	"MiniGames/snake/player"
	"fmt"
	"image/color"

	"github.com/JeremyBelleIsle/gameutil"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type SnakeGame struct {
	Apple  apple.Apple
	Player player.Player
	Over   bool
}

func Init(appleV *apple.Apple, playerV *player.Player) {
	*appleV = apple.New()
	playerV.Head = player.NewHead()
}

func Reset(appleV *apple.Apple, playerV *player.Player) {
	*appleV = apple.Apple{}
	*playerV = player.Player{}
	Init(appleV, playerV)
}

func Run(player *player.Player, apple *apple.Apple, backToHomeButton backToHomeButton.HomeButton) {
	if player.IsOver() {
		return
	}

	player.ChangeDirection()
	player.Head.MoveHead()
	player.RefreshCoordinates()
	player.MoveBody()
	player.PopBodyParts()
	player.TouchApple(apple)
}

func Draw(apple apple.Apple, player player.Player, screen *ebiten.Image, homeButton backToHomeButton.HomeButton, mplusSource *text.GoTextFaceSource) {
	apple.Draw(screen)
	player.Draw(screen)

	if player.IsOver() {
		vector.DrawFilledRect(screen, 0, 0, interfaceSettings.ScreenWidth, interfaceSettings.ScreenHeight, color.RGBA{0, 0, 0, 128}, false)

		txt := fmt.Sprintf("Score: %d", player.Lenght)
		size := 20
		x, y := (interfaceSettings.ScreenWidth/2)-((len(txt)*size)/2), (interfaceSettings.ScreenHeight/2)+100
		clr := color.RGBA{57, 255, 20, 255}

		gameutil.DrawText(txt, size, interfaceSettings.ScreenWidth, float64(x), y, 0, screen, clr, mplusSource)

		homeButton.Draw(screen, mplusSource)
	}

}
