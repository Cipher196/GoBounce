package enemy

import (
	"GoBounce/internal/config"
)

type Enemy struct {
	Centerx int32
	Centery int32
}

func NewEnemy(x int32, y int32) Enemy {
	return Enemy{
		Centerx: x,
		Centery: y,
	}
}

func (e *Enemy) Update(bx float32) {
	e.Centerx = int32(bx - float32(config.PlayerSize)/2)
}
