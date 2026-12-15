package ball

import (
	"GoBounce/internal/config"
	"GoBounce/internal/enemy"
	"GoBounce/internal/player"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Ball struct {
	Centerx   float32
	Centery   float32
	Radius    float32
	Velocityx float32
	Velocityy float32
}

func NewBall(x float32, y float32, r float32, vx float32, vy float32) Ball {
	return Ball{
		Centerx:   x,
		Centery:   y,
		Radius:    r,
		Velocityx: vx,
		Velocityy: vy,
	}
}

func (b *Ball) Update(p *player.Player, e *enemy.Enemy) {
	b.Centerx += b.Velocityx * config.Dt
	b.Centery += b.Velocityy * config.Dt

	if b.Centerx > float32(config.ScreenWidth)-2*b.Radius {
		b.Centerx = float32(config.ScreenWidth) - 2*b.Radius
		b.Velocityx *= -1
	} else if b.Centerx < 2*b.Radius {
		b.Centerx = 2 * b.Radius
		b.Velocityx *= -1
	}

	if rl.CheckCollisionCircleRec(rl.Vector2{X: b.Centerx, Y: b.Centery},
		b.Radius,
		rl.Rectangle{X: float32(p.Centerx), Y: float32(p.Centery), Width: float32(config.PlayerSize), Height: float32(config.Boundary)}) {
		b.Velocityy *= -1
		b.Centery -= 1
	}

	if rl.CheckCollisionCircleRec(rl.Vector2{X: b.Centerx, Y: b.Centery},
		b.Radius,
		rl.Rectangle{X: float32(e.Centerx), Y: float32(e.Centery), Width: float32(config.PlayerSize), Height: float32(config.Boundary)}) {
		b.Velocityy *= -1
		b.Centery += 1
	}
}
