package main

import (
	"io"
	"log"
	"net"
	"os"
	"time"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	_, err := io.Copy(conn, conn)
	if err != nil {
		return
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	ln, err := net.Listen("tcp", net.JoinHostPort("", port))

	if err != nil {
		log.Fatal("server not listening: ", err)
	}
	log.Println("Server listening on:", port)

	for {
		// Accept incoming connections
		conn, err := ln.Accept()
		if err != nil {
			log.Println("unable to accept connection: ", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}

		go handleConnection(conn)
	}
}
