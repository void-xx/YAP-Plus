package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// DONE: Reset the game when one of the player reach 10 scores
// TODO: Create Scene Manager
// TODO: Separate Paddle & Ball with their respective method into different file (OOP Like)
// TODO: Accelerate ball when colliding with paddle
// TODO: Calculate ball's trajectory
// TODO: Normalize ball velocity

type movementState int

const (
	IDLE movementState = iota
	UP
	DOWN
)

type Paddle struct {
	Position  rl.Vector2
	Dimension rl.Vector2
	Speed     float32
	State     movementState
}

type Ball struct {
	Position rl.Vector2
	Velocity rl.Vector2
	Radius   float32
}

const (
	screenWidth  int32 = 800
	screenHeight int32 = 600

	paddleWidth  float32 = 24
	paddleHeight float32 = 128
	paddleSpeed  float32 = 400

	paddleMargin float32 = 8
)

var (
	players = [2]Paddle{
		{
			Position:  rl.Vector2{X: 0 + paddleMargin, Y: float32(screenHeight)/2 - paddleHeight/2},
			Dimension: rl.Vector2{X: paddleWidth, Y: paddleHeight},
			Speed:     paddleSpeed,
		},
		{
			Position:  rl.Vector2{X: float32(screenWidth) - paddleWidth - paddleMargin, Y: float32(screenHeight)/2 - paddleHeight/2},
			Dimension: rl.Vector2{X: paddleWidth, Y: paddleHeight},
			Speed:     paddleSpeed,
		},
	}

	ball = Ball{
		Radius:   12,
		Velocity: rl.Vector2{X: 200, Y: 200},
		Position: rl.Vector2{X: float32(screenWidth) / 2, Y: float32(screenHeight) / 2},
	}

	scores   = [2]uint8{0, 0}
	isPaused = false
)

func (self Paddle) Draw(color rl.Color) {
	rl.DrawRectangleV(self.Position, self.Dimension, color)
}

func (self Ball) Draw(color rl.Color) {
	rl.DrawCircleV(self.Position, self.Radius, color)
}

func (self *Ball) Update(delta float32) {
	actualSpeed := rl.Vector2Scale(self.Velocity, delta)
	screenHeight := rl.GetScreenHeight()

	self.Position = rl.Vector2Add(self.Position, actualSpeed)

	if self.Position.Y-self.Radius <= 0 ||
		self.Position.Y+self.Radius >= float32(screenHeight) {
		self.Velocity.Y *= -1
	}
}

func (self *Paddle) Update(delta float32) {
	State := self.State

	switch State {
	case UP:
		self.Position.Y -= self.Speed * delta
	case DOWN:
		self.Position.Y += self.Speed * delta
	}

	if self.Position.Y <= 0 {
		self.Position.Y = 0
	}

	if self.Position.Y+self.Dimension.Y >= float32(rl.GetScreenHeight()) {
		self.Position.Y = float32(rl.GetScreenHeight()) - self.Dimension.Y
	}
}

func (self *Ball) Reset() {
	self.Position.X = float32(screenWidth) / 2
	self.Position.Y = float32(screenHeight) / 2
}

func (self *Paddle) Reset() {
	self.Position.Y = float32(screenHeight/2) - self.Dimension.Y/2
}

func gameReset() {
	ball.Reset()
	for i := range players {
		players[i].Reset()
		scores[i] = 0
	}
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

func setup() {
	rl.InitWindow(screenWidth, screenHeight, "Yet Another Pong+")
	rl.SetTargetFPS(60)
}

func clean() {
	rl.CloseWindow()
}

func input() {
	if rl.IsKeyDown(rl.KeyW) {
		players[0].State = UP
	} else if rl.IsKeyDown(rl.KeyS) {
		players[0].State = DOWN
	} else {
		players[0].State = IDLE
	}

	if rl.IsKeyDown(rl.KeyUp) {
		players[1].State = UP
	} else if rl.IsKeyDown(rl.KeyDown) {
		players[1].State = DOWN
	} else {
		players[1].State = IDLE
	}

	if isPaused && rl.IsKeyPressed(rl.KeyEnter) {
		isPaused = false
		gameReset()
	}
}

func update(delta float32) {
	if !isPaused {
		for i := range players {
			players[i].Update(delta)
		}
		ball.Update(delta)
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

	if scores[0] == 10 || scores[1] == 10 {
		isPaused = true
	}
}

func render() {
	rl.BeginDrawing()
	if !isPaused {
		rl.ClearBackground(rl.Black)
		for _, player := range players {
			rl.DrawRectangleV(player.Position, player.Dimension, rl.White)
		}

		rl.DrawCircleV(ball.Position, ball.Radius, rl.White)

		rl.DrawLine(screenWidth/2, 0, screenWidth/2, screenHeight, rl.White)

		rl.DrawText(fmt.Sprint(scores[0]), screenWidth/4, 20, 48, rl.White)
		rl.DrawText(fmt.Sprint(scores[1]), screenWidth/4*3-rl.MeasureText(fmt.Sprint(scores[1]), 48), 20, 48, rl.White)
	} else {
		mainText := ""
		for i := range scores {
			if scores[i] == 10 {
				mainText = fmt.Sprintf("Player %d Wins", i+1)
			}
		}
		mainFontSize := 48
		mainTextLength := rl.MeasureText(mainText, int32(mainFontSize))

		subText := "Press enter to start over again"
		subFontSize := 24
		subTextLength := rl.MeasureText(subText, int32(subFontSize))

		subMarginTop := float32(mainFontSize) * 1.025

		rl.DrawText(mainText, screenWidth/2-mainTextLength/2, screenHeight/2-int32(mainFontSize)/2, int32(mainFontSize), rl.White)
		rl.DrawText(subText, screenWidth/2-subTextLength/2, screenHeight/2+int32(subMarginTop), int32(subFontSize), rl.White)
	}

	rl.EndDrawing()
}
