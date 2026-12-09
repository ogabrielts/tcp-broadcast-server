package main

import (
	"broadcast/internal/server"
	"log"
)

func main() {
	log.Println("Server started running.")

	server.InitServer()
}
