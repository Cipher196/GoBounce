package main

import (
	"GoBounce/internal/ball"
	"GoBounce/internal/config"
	"GoBounce/internal/draw"
	"GoBounce/internal/enemy"
	"GoBounce/internal/player"
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func sign() float32 {
	x := rand.Float32()
	if x < 0.5 {
		return -1
	}
	return 1
}

func main() {
	rl.InitWindow(config.ScreenWidth, config.ScreenHeight, "Raylib Go Test")
	defer rl.CloseWindow()

	rl.SetTargetFPS(config.FPS)

	vx := rand.Float32() * sign()
	vy := float32(math.Sqrt(1-math.Pow(float64(vx), 2))) * sign()

	vx *= config.BallVelocity
	vy *= config.BallVelocity

	ball := ball.NewBall(float32(config.ScreenWidth/2), float32(config.ScreenHeight/2), config.BallRadius, vx, vy)
	player := player.NewPlayer(config.ScreenWidth/2, config.ScreenHeight-config.Boundary)
	enemy := enemy.NewEnemy(config.ScreenWidth/2, 0)

	for !rl.WindowShouldClose() {
		update(&player, &enemy, &ball)
		rl.BeginDrawing()
		rl.ClearBackground(rl.White)
		draw.Draw(ball, player, enemy)
		rl.EndDrawing()
	}
}

func update(p *player.Player, e *enemy.Enemy, b *ball.Ball) {
	input := int32(0)
	if rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft) {
		input = -1
	} else if rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight) {
		input = 1
	}
	p.Update(input)

	b.Update(p, e)
	bx:=b.Centerx
	e.Update(bx)
}
