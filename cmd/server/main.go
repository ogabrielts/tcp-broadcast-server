package main

import (
	"broadcast/internal/server"
	"fmt"
)

func main() {
	fmt.Println("This is server side")

	server.InitServer()
}
