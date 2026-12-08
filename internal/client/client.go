package client

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func InitClient() {
	conn, err := net.Dial("tcp", ":8000")
	if err != nil {
		log.Fatalf("Failed to dial to server: %v\n" ,err)
	}
	defer conn.Close()

	go func() {
		serverReader := bufio.NewReader(conn)
		for {
			msg, err := serverReader.ReadBytes(byte('\n'))
			if err != nil {
				if err != io.EOF {
					log.Fatalf("Read error: %v\n", err)
				}
				log.Fatalf("%s", msg)
			}

			fmt.Printf("%s", msg)
		}
	}()

	inputReader := bufio.NewReader(os.Stdin)
	for {
		msg, err := inputReader.ReadBytes(byte('\n'))
		if err != nil {
			if err != io.EOF {
				log.Fatalf("Read error: %v\n", err)
				continue
			}
			log.Fatalf("%s", msg)
		}

		_, err = conn.Write(msg)
		if err != nil {
			fmt.Printf("Failed to send message to the server: %v\n", err)
			continue
		}
	}
}
