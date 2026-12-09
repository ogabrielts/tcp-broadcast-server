package server

import (
	"net"
	"sync"
)

type user struct {
	Username string
	Conn net.Conn
	Send chan []byte
}

type server struct {
	Users map[*user]bool
	Register chan *user
	Unregister chan *user
	Broadcast chan []byte
	Mu sync.Mutex
}
