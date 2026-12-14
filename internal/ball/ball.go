package ball

import "GoBounce/internal/config"

type Ball struct {
	Centerx   int32
	Centery   int32
	Radius    float32
	Velocityx float32
	Velocityy float32
}

func NewBall(x int32, y int32, r float32, vx float32, vy float32) Ball {
	return Ball{
		Centerx:   x,
		Centery:   y,
		Radius:    r,
		Velocityx: vx,
		Velocityy: vy,
	}
}

func (b *Ball) Update() {
	b.Centerx += int32(b.Velocityx * config.Dt)
	b.Centery += int32(b.Velocityy * config.Dt)
}
