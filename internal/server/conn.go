package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

func InitServer() {
	listener, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatalf("Failed to listen to server: %v\n", err)
	}
	defer listener.Close()

	server := NewServer()
	go server.Run()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Failed to accept connection: %v\n", err)
			continue
		}

		go handleConn(conn, server)
	}
}

func handleConn(conn net.Conn, server *server) {
	reader := bufio.NewReader(conn)
	username, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Failed to read username: %v\n", err)
	}
	username = strings.TrimSpace(username)

	newUser := &user{
		Username: username,
		Conn: conn,
		Send: make(chan []byte),
	}
	server.Register<- newUser

	defer func() {
		disconnect := fmt.Sprintf("---- %s has left the chat.\n", newUser.Username)
		server.Broadcast<- []byte(disconnect)
		server.Unregister<- newUser
		conn.Write([]byte("---- You left the chat.\n"))
		conn.Close()
	}()

	go func() {
		for msg := range newUser.Send {
			fmt.Fprintf(newUser.Conn, "%s", msg)
		}

		conn.Close()
	}()

	connect := fmt.Sprintf("---- %s has joined the chat.\n", newUser.Username)
	server.Broadcast<- []byte(connect)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		received := scanner.Text()
		msg := fmt.Sprintf("(%s) - %s: %s\n", time.Now().Format(time.TimeOnly), newUser.Username, received)
		server.Broadcast<- []byte(msg)
	}
}
