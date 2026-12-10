package draw

import (
	"GoBounce/internal/ball"
	"GoBounce/internal/config"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func Draw(ball ball.Ball) {
	// rl.DrawText("It works", 350, 200, 20, rl.Gray)
	rl.DrawRectangle(0, 0, config.Boundary, config.ScreenHeight, rl.Gray)
	rl.DrawRectangle(config.ScreenWidth-config.Boundary, 0, config.Boundary, config.ScreenHeight, rl.Gray)
	rl.DrawCircle(ball.Centerx, ball.Centery, ball.Radius, rl.Gray)
}
