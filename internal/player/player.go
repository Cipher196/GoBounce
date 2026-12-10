package player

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
