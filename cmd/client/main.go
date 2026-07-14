package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:6379")
	if err != nil {
		fmt.Println("Connection Failed", err)
		return
	}

	defer conn.Close()

	fmt.Println("Connected.")

	message := "PING"

	_, err = conn.Write([]byte(message))
	if err != nil {
		fmt.Println("Write failed:", err)
		return
	}

	fmt.Println("Sent:", message)
}
