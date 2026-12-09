package main

import (
	"broadcast/internal/client"
	"log"
	"os"
)

func main() {
	args := os.Args

	if len(args) > 2 {
		log.Fatalf("Too much arguments.\n")
	}
	
	client.InitClient(args[1])
}
