package server

import (
	"fmt"
	"log"
)

func NewServer() *server {
	return &server{
		Users: make(map[*user]bool),
		Register: make(chan *user),
		Unregister: make(chan *user),
		Broadcast: make(chan []byte),
	}
}

func (s *server) Run() {
	for {
		select {
		case user := <-s.Register:
			s.Mu.Lock()
			s.Users[user] = true
			log.Printf("%s has joined the chat.\n", user.Username)
			s.Mu.Unlock()

		case user := <-s.Unregister:
			s.Mu.Lock()
			if _, ok := s.Users[user]; ok {
				delete(s.Users, user)
				close(user.Send)
				log.Printf("%s has left the chat.\n", user.Username)
			}
			s.Mu.Unlock()

		case msg := <-s.Broadcast:
			s.Mu.Lock()
			log.Printf("%s", msg)
			for user := range s.Users {
				select {
				case user.Send<- msg:
				default:
					delete(s.Users, user)
					close(user.Send)
					log.Printf("Broadcast error. %s has left the chat.\n", user.Username)

					fmt.Fprintf(user.Conn, "%s has left the chat.\n", user.Username)
				}
			}
			s.Mu.Unlock()
		}
	}
}
