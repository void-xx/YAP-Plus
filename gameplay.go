package main

import rl "github.com/gen2brain/raylib-go/raylib"
import "fmt"

func ternary[T any](expr bool, truecase, falsecase T) T {
	var ret T

	if expr {
		ret = truecase
	} else {
		ret = falsecase
	}

	return ret
}

func showGameplay() {
	var (
		screenWidth  int32 = int32(rl.GetScreenWidth())
		screenHeight int32 = int32(rl.GetScreenHeight())
		fontSize     int32 = 48
		offsetY      int32 = 20
	)

	for _, player := range players {
		rl.DrawRectangleV(player.Position, player.Dimension, rl.White)
	}

	ballColor := ternary(scores[0] == scoreCap || scores[1] == scoreCap, rl.Blank, rl.White)
	rl.DrawCircleV(ball.Position, ball.Radius, ballColor)

	rl.DrawLine(screenWidth/2, 0, screenWidth/2, screenHeight, rl.White)

	rl.DrawText(fmt.Sprint(scores[0]), screenWidth/4, offsetY, fontSize, rl.White)
	rl.DrawText(fmt.Sprint(scores[1]),
		screenWidth/4*3-rl.MeasureText(fmt.Sprint(scores[1]), fontSize), offsetY,
		fontSize, rl.White)
}
