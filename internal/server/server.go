package server

import (
	"fmt"
	"io"
	"net"
	"redis/internal/executor"
	"redis/internal/parser"
)

type Server struct {
	Addr string
}

func NewServer(addr string) *Server {
	return &Server{
		Addr: addr,
	}
}

func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return err
	}

	defer listener.Close()

	fmt.Println("Redis listening on ", s.Addr)

	for {
		fmt.Println("Waiting for a client")

		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept Failed", err)
			continue
		}
		fmt.Println("Accept() returned!")
		go s.handleConnection(conn)

	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Client connected from", conn.RemoteAddr())

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				fmt.Println("\n Client disconnected")
			} else {
				fmt.Println("Read Failed", err)
			}
			return
		}
		message := string(buffer[:n])

		cmd, err := parser.Parse(message)
		if err != nil {
			fmt.Println("Parsing error:", err)
			continue
		}

		response := executor.Execute(cmd)
		fmt.Println(response)

		_, err = conn.Write([]byte(response))
		if err != nil {
			fmt.Println("Write Failed", err)
			return
		}

		fmt.Println("Response Sent successfully.")

	}
}
