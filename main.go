package main

import (
	"GoBounce/internal/ball"
	"GoBounce/internal/config"
	"GoBounce/internal/draw"
	"GoBounce/internal/enemy"
	"GoBounce/internal/player"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(config.ScreenWidth, config.ScreenHeight, "Raylib Go Test")
	defer rl.CloseWindow()

	rl.SetTargetFPS(config.FPS)

	ball := ball.NewBall(config.ScreenWidth/2, config.ScreenHeight/2, config.BallRadius)
	player := player.NewPlayer(config.ScreenWidth/2, config.ScreenHeight-config.Boundary)
	enemy := enemy.NewEnemy(config.ScreenWidth/2, 0)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.White)
		draw.Draw(ball, player,enemy)
		rl.EndDrawing()
	}
}
