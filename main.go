package main

import (
	"MiniGames/backToHomeButton"
	flappybird "MiniGames/flappyBird"
	"MiniGames/interfaceSettings"
	"MiniGames/menu"
	"MiniGames/snake"
	"MiniGames/tic_tac_toe"
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type MiniGame interface {
	Draw(screen *ebiten.Image)
}

type Game struct {
	snakeGame        snake.SnakeGame
	flappyBirdGame   flappybird.FlappyBirdGame
	backToHomeButton backToHomeButton.HomeButton
}

var mplusSource *text.GoTextFaceSource

func (g *Game) Update() error {
	println(len(g.flappyBirdGame.Pipes))

	switch menu.CurrentGame {
	case menu.Menu:
		menu.ClickOnMiniGame(&g.snakeGame.Apple, &g.snakeGame.Player, &g.flappyBirdGame)
	case menu.TicTacToe:
		tic_tac_toe.Run()

		if tic_tac_toe.IsOver() {
			if g.backToHomeButton.Clic() {
				tic_tac_toe.Reset()
				menu.CurrentGame = menu.Menu
			}
		}
	case menu.Snake:
		snake.Run(&g.snakeGame.Player, &g.snakeGame.Apple, g.backToHomeButton)

		if g.snakeGame.Player.IsOver() {
			if g.backToHomeButton.Clic() {
				snake.Reset(&g.snakeGame.Apple, &g.snakeGame.Player)
				menu.CurrentGame = menu.Menu
			}
		}
	case menu.FlappyBird:
		flappybird.Run(&g.flappyBirdGame)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if menu.CurrentGame == menu.Menu {
		menu.Draw(screen, mplusSource)
	} else {
		switch menu.CurrentGame {
		case menu.TicTacToe:
			tic_tac_toe.Draw(screen, mplusSource)

			if tic_tac_toe.IsOver() {
				g.backToHomeButton.Draw(screen, mplusSource)
			}

		case menu.Snake:
			snake.Draw(g.snakeGame.Apple, g.snakeGame.Player, screen, g.backToHomeButton, mplusSource)
		case menu.FlappyBird:
			flappybird.Draw(screen, g.flappyBirdGame)
		}
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return interfaceSettings.ScreenWidth, interfaceSettings.ScreenHeight
}

func main() {
	ebiten.SetWindowSize(interfaceSettings.ScreenWidth, interfaceSettings.ScreenHeight)
	ebiten.SetWindowTitle("")

	s, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.PressStart2P_ttf))

	if err != nil {
		log.Fatal(err)
	}

	mplusSource = s

	menu.Init()
	if err := ebiten.RunGame(&Game{backToHomeButton: backToHomeButton.New()}); err != nil {
		log.Fatal(err)
	}
}
