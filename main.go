package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	var ScreenHeight int32 = 450
	var ScreenWidth int32 = 800
	var ScoreBarHeight int32 = 50
	var GameHeight int32 = 400
	var GameWidth int32 = 800
	var BarHeight int32 = 70
	var BarWidth int32 = 15
	var LeftBarX int32 = 0
	var LeftBarY int32 = (GameHeight/2) + ScoreBarHeight
	var RightBarX int32 = ScreenWidth - BarWidth
	var RightBarY int32 = (GameHeight/2) + ScoreBarHeight

	var RightScore = 0
	var LeftScore = 0

  rl.InitWindow(ScreenWidth, ScreenHeight, "bouncy ball")
	defer rl.CloseWindow()
	rl.SetTargetFPS(120)

	var xCord int32
	var yCord int32
	var radius float32
	xCord = 300
	yCord = 400
	radius = 10
	/*
	(0,0)  x axis
  ┌──────────────────────────────┐
  │                              │
  │                              │
  │y axis                        │
  │                              │
  └──────────────────────────────┘
  (0, H)                    (W, H)
	*/
	xDir := true
	yDir := true

  for !rl.WindowShouldClose() {
    rl.BeginDrawing()
    rl.ClearBackground(rl.RayWhite)

		// input and update bar position
		if rl.IsKeyDown(rl.KeyD) && LeftBarY + BarHeight + 1 <= ScreenHeight {
			LeftBarY += 1
		}
		if rl.IsKeyDown(rl.KeyF) && LeftBarY - 1 >= ScoreBarHeight {
			LeftBarY -= 1
		}

		if rl.IsKeyDown(rl.KeyJ) && RightBarY + BarHeight + 1 <= ScreenHeight {
			RightBarY += 1
		}
		if rl.IsKeyDown(rl.KeyK) && RightBarY - 1 >= ScoreBarHeight {
			RightBarY -= 1
		}

		LeftBarRec := rl.NewRectangle(float32(LeftBarX), float32(LeftBarY), float32(BarWidth), float32(BarHeight))
		RightBarRec := rl.NewRectangle(float32(RightBarX), float32(RightBarY), float32(BarWidth), float32(BarHeight))

		if rl.CheckCollisionCircleRec(rl.NewVector2(float32(xCord), float32(yCord)), radius, LeftBarRec) || rl.CheckCollisionCircleRec(rl.NewVector2(float32(xCord), float32(yCord)), radius, RightBarRec) {
				xDir = !xDir
		}
		// update direction
		if yCord + 1 + int32(radius/2) >= ScoreBarHeight + GameHeight || yCord - 1 - int32(radius/2) <= ScoreBarHeight {
			yDir = !yDir
		}

		if xCord + 1 + int32(radius/2) >= GameWidth || xCord - 1 - int32(radius/2) <= 0 {
			if xCord + 1 + int32(radius/2) == GameWidth || xCord - 1 - int32(radius/2) == 0 {
				if xCord + 1 + int32(radius/2) == GameWidth {
					LeftScore += 1
					xDir = false
				} else {
					RightScore += 1
					xDir = true
				}
				xCord = 400
				yCord = 300
			} else {
				xDir = !xDir
			}
		}

		// update coordinates
		if xDir {
			xCord += 1
		} else {
			xCord -= 1
		}

		if yDir {
			yCord += 1
		} else {
			yCord -= 1
		}

		rl.DrawText(fmt.Sprintf("Score: %d - %d", LeftScore, RightScore), ScoreBarHeight/2, 10, 40, rl.Black)
		// x axis, y axis, radius
		rl.DrawCircle(xCord, yCord, radius, rl.Red)

		rl.DrawRectangle(LeftBarX, LeftBarY, BarWidth, BarHeight, rl.Blue)
    rl.DrawRectangle(RightBarX, RightBarY, BarWidth, BarHeight, rl.Blue)

    rl.EndDrawing()
  }
}
