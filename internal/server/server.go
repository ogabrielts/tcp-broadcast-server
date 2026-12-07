package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
)

func InitServer() {
	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatalf("Failed to listen to server: %v\n", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v\n", err)
			continue
		}

		go handleConn(conn)

	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	
	for {
		msg, err := reader.ReadBytes(byte('\n'))
		if err != nil {
			if err != io.EOF {
				log.Fatalf("Read error: %v\n", err)
			}
			return
		}

		if _, err := conn.Write(msg); err != nil {
			log.Fatalf("Write error: %v\n", err)
		}
		
		fmt.Printf("user: %s", msg)

		line := fmt.Sprintf("echo %s", msg)
		conn.Write([]byte(line))
	}	
}
