package main

import (
	"codeberg.org/yap+/src/class"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// DONE: Reset the game when one of the player reach 10 scores
// DONE: Create Scene Manager
// DONE: Separate Paddle & Ball with their respective method into different file (OOP Like)
// TODO: Accelerate ball when colliding with paddle
// TODO: Calculate ball's trajectory
// TODO: Normalize ball velocity

const (
	screenWidth  int32 = 800
	screenHeight int32 = 600

	paddleWidth  float32 = 24
	paddleHeight float32 = 128
	paddleSpeed  float32 = 400
	paddleMargin float32 = 8

	scoreCap uint8 = 10
)

type Scene int

const (
	gameplay Scene = iota
	gameover
)

var (
	players [2]class.Paddle
	ball    class.Ball

	scores   = [2]uint8{0, 0}
	isPaused = false

	currentScene Scene = gameplay
)

func resetGame() {
	ball.Reset()
	for i := range players {
		scores[i] = 0
		players[i].Reset()
	}
}

func setup() {
	rl.InitWindow(screenWidth, screenHeight, "Yet Another Pong+")
	rl.SetTargetFPS(60)

	const (
		paddleMidY = paddleHeight / 2
		centerY    = screenHeight / 2
	)

	for i := range players {
		players[i].Dimension = rl.NewVector2(paddleWidth, paddleHeight)
		players[i].Speed = paddleSpeed
	}

	players[0].SetPosition(0+paddleMargin, float32(centerY)-paddleMidY)
	players[1].SetPosition(
		float32(screenWidth)-paddleWidth-paddleMargin,
		float32(centerY)-paddleMidY,
	)

	ball = class.MakeBall(float32(screenWidth)/2, float32(screenHeight)/2, 12)
	ball.Velocity = rl.NewVector2(200, 200)
}

func clean() {
	rl.CloseWindow()
}

func main() {
	setup()

	for !rl.WindowShouldClose() {
		input()
		update(rl.GetFrameTime())
		render()
	}

	clean()
}

func input() {
	keys := [2][2]int32{{rl.KeyW, rl.KeyS}, {rl.KeyUp, rl.KeyDown}}

	for i := range players {
		switch {
		case rl.IsKeyDown(keys[i][0]):
			players[i].State = class.PaddleUp
		case rl.IsKeyDown(keys[i][1]):
			players[i].State = class.PaddleDown
		default:
			players[i].State = class.PaddleIdle
		}
	}

	if isPaused && rl.IsKeyPressed(rl.KeyEnter) {
		currentScene = gameplay
		isPaused = false
		resetGame()
	}
}

func update(delta float32) {
	if !isPaused {
		ball.Update(delta)
		for i := range players {
			players[i].Update(delta)
		}
	}

	// update scores
	if ball.Position.X-ball.Radius <= 0 {
		scores[1] += 1
		ball.Reset()
	}

	if ball.Position.X+ball.Radius >= float32(screenWidth) {
		scores[0] += 1
		ball.Reset()
	}

	// check collision between ball and players' paddle
	for _, player := range players {
		paddle := rl.Rectangle{
			X:      player.Position.X,
			Y:      player.Position.Y,
			Width:  player.Dimension.X,
			Height: player.Dimension.Y,
		}

		if rl.CheckCollisionCircleRec(ball.Position, ball.Radius, paddle) {
			ball.Velocity.X *= -1
		}
	}

	if scores[0] == scoreCap || scores[1] == scoreCap {
		currentScene = gameover
		isPaused = true
	}
}

func render() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)

	switch currentScene {
	case gameover:
		showGameover()
		fallthrough
	case gameplay:
		showGameplay()
	}

	rl.EndDrawing()
}
