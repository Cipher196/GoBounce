package main

import (
	"GoBounce/internal/ball"
	"GoBounce/internal/config"
	"GoBounce/internal/draw"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(config.ScreenWidth, config.ScreenHeight, "Raylib Go Test")
	defer rl.CloseWindow()

	rl.SetTargetFPS(config.FPS)

	ball := ball.NewBall(config.ScreenWidth/2, config.ScreenHeight/2, config.BallRadius)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.White)
		draw.Draw(ball)
		rl.EndDrawing()
	}
}
