package player

import (
	"GoBounce/internal/config"
)

type Player struct {
	Centerx int32
	Centery int32
}

func NewPlayer(x int32, y int32) Player {
	return Player{
		Centerx: x,
		Centery: y,
	}
}

func (p *Player) Update(input int32) {
	if !(p.Centerx <= 0 && input < 0) && !(p.Centerx >= config.ScreenWidth-config.PlayerSize && input > 0) {
		p.Centerx += input * config.PlayerSpeed
	}
}
