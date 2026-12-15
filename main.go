package main

import (
	"GoBounce/internal/ball"
	"GoBounce/internal/config"
	"GoBounce/internal/draw"
	"GoBounce/internal/enemy"
	"GoBounce/internal/netcode"
	"GoBounce/internal/player"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func sign() float32 {
	x := rand.Float32()
	if x < 0.5 {
		return -1
	}
	return 1
}

func host_or_join() net.Conn {
	fmt.Println("Do you want to \n\t 1) host the game \n\t or \n\t 2) join the game")
	fmt.Print("(1 or 2) > ")

	var n int
	_, err := fmt.Scan(&n)
	if err != nil {
		log.Fatal(err)
	}

	var conn net.Conn

	if n == 1 {
		conn, err = netcode.Host()
	} else if n == 2 {
		fmt.Print("Enter Host address (ip:port) > ")
		var addr string
		fmt.Scan(&addr)
		conn, err = netcode.Join(addr)
	} else {
		log.Fatal("Invalid Input!!!")
	}

	if err != nil {
		log.Fatal(err)
	}

	return conn
}

func main() {

	conn := host_or_join()
	defer conn.Close()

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
	bx := b.Centerx
	e.Update(bx)
}
