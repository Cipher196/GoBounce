package ball

type Ball struct {
	Centerx int32
	Centery int32
	Radius  float32
}

func NewBall(x int32, y int32, r float32) Ball {
	return Ball{
		Centerx: x,
		Centery: y,
		Radius:  r,
	}
}
