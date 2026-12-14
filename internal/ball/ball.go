package ball

import "GoBounce/internal/config"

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

func (b *Ball) Update() {
	b.Centerx += b.Velocityx * config.Dt
	b.Centery += b.Velocityy * config.Dt
}
