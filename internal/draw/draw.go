package draw

import (
	"GoBounce/internal/ball"
	"GoBounce/internal/config"
	"GoBounce/internal/enemy"
	"GoBounce/internal/player"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func Draw(ball ball.Ball, player player.Player, enemy enemy.Enemy) {
	// rl.DrawText("It works", 350, 200, 20, rl.Gray)
	rl.DrawRectangle(0, 0, config.Boundary, config.ScreenHeight, rl.Gray)
	rl.DrawRectangle(config.ScreenWidth-config.Boundary, 0, config.Boundary, config.ScreenHeight, rl.Gray)
	rl.DrawCircle(int32(ball.Centerx), int32(ball.Centery), ball.Radius, rl.Gray)
	rl.DrawRectangle(player.Centerx, player.Centery, config.PlayerSize, config.Boundary, rl.Gray)
	rl.DrawRectangle(enemy.Centerx, enemy.Centery, config.PlayerSize, config.Boundary, rl.Gray)

}
