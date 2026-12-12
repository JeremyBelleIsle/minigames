package flappybird

import (
	"MiniGames/flappyBird/bird"
	"MiniGames/flappyBird/pipe"

	"github.com/hajimehoshi/ebiten/v2"
)

type FlappyBirdGame struct {
	Bird            bird.Bird
	Pipes           []pipe.Pipe
	AddPipeCooldown int
}

func Init(birdV *bird.Bird, addPipeCooldown *int) {
	*birdV = bird.New()
	*addPipeCooldown = 180
}

func Run(FlappyBirdGame *FlappyBirdGame) {
	FlappyBirdGame.Bird.Input()
	FlappyBirdGame.Bird.Move()

	for i := range FlappyBirdGame.Pipes {
		p := &FlappyBirdGame.Pipes[i]

		if FlappyBirdGame.AddPipeCooldown <= 0 {
			FlappyBirdGame.AddPipeCooldown = 60

			pipe1, pipe2 := pipe.New()
			FlappyBirdGame.Pipes = append(FlappyBirdGame.Pipes, pipe1)
			FlappyBirdGame.Pipes = append(FlappyBirdGame.Pipes, pipe2)
		} else {
			FlappyBirdGame.AddPipeCooldown--
		}
		p.Move()
	}
}

func Draw(screen *ebiten.Image, flappyBirdGame FlappyBirdGame) {
	flappyBirdGame.Bird.Draw(screen)

	for _, p := range flappyBirdGame.Pipes {
		p.Draw(screen)
	}
}
