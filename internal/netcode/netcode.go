package netcode

import (
	"fmt"
	"net"
	"time"
)

const port string = "8081"

func Host() (net.Conn, error) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, err
	}
	defer ln.Close() // one opponent. hence stop listern after we get him

	fmt.Printf("\nYou are Host!! \n\n \t Ask your Friend to join: %s:%s \n\n", localip(), port)
	fmt.Println("Waiting for your Friend...")

	conn, err := ln.Accept()
	if err != nil {
		return nil, err
	}

	fmt.Println("Opponent connected")
	return conn, nil
}

func localip() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}

func Join(addr string) (net.Conn, error) {
	return net.DialTimeout("tcp", addr, 5*time.Second)
}
