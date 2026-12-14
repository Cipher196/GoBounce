package enemy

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

func (e *Enemy) Update() {

}
