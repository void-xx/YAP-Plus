package main

import rl "github.com/gen2brain/raylib-go/raylib"
import "fmt"

func showGameover() {
	createWinnerText := func() string {
		ret := ""

		for i := range scores {
			if scores[i] == 10 {
				ret = fmt.Sprintf("Player %d Wins", i+1)
			}
		}

		return ret
	}

	var (
		screenWidth  int32 = int32(rl.GetScreenWidth())
		screenHeight int32 = int32(rl.GetScreenHeight())

		mainFontSize int32 = 48
		subFontSize  int32 = 24

		mainText = createWinnerText()
		subText  = "Press enter to start over again"

		mainTextLength = rl.MeasureText(mainText, int32(mainFontSize))
		subTextLength  = rl.MeasureText(subText, int32(subFontSize))

		subMarginTop = float32(mainFontSize) * (1.618 / 2)
	)

	rl.DrawText(mainText,
		screenWidth/2-mainTextLength/2, screenHeight/2-mainFontSize/2,
		mainFontSize, rl.White)

	rl.DrawText(subText,
		screenWidth/2-subTextLength/2, screenHeight/2+int32(subMarginTop),
		subFontSize, rl.White)
}
