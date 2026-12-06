package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	listen, err := net.Listen("tcp", net.JoinHostPort("", port))
	if err != nil {
		log.Fatal("server not listening: ", err)
	}
	log.Println("server listening on:", port)

	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Println("unable to accept connection: ", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		var msg [9]byte
		_, err := io.ReadFull(reader, msg[:])
		if err != nil {
			log.Println("unable to read: ", err)
			return
		}

		switch msg[0] {
		case 'I':
			// Insert operation
			fmt.Println("Handling operation")
			// first int32 and timestamp conversion
			rawFirst := binary.BigEndian.Uint32(msg[1:5])
			fmt.Println(rawFirst)
			// last int32
			rawSecond := binary.BigEndian.Uint32(msg[5:])
			fmt.Println(rawSecond)
		case 'Q':
			fmt.Println("Handling operation")
			// first int32 and timestamp conversion
			rawMin := binary.BigEndian.Uint32(msg[1:5])
			fmt.Println(rawMin)
			// last int32 max timestamp
			rawMax := int32(binary.BigEndian.Uint32(msg[5:]))
			fmt.Println(rawMax)
		default:
			// undefined behaviour
			return

		}

	}
}
