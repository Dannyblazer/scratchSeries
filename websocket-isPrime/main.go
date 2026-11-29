package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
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
		// Accept raw tcp connections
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
	conn.SetDeadline(time.Now().Add(10 * time.Second))

	reader := bufio.NewReader(conn) // Wrap conn in a buffered reader to read line-by-line

	requestLine, err := reader.ReadString('\n')
	if err != nil {
		return
	}

	parts := strings.Fields(requestLine)
	if len(parts) < 3 {
		writeResponse(conn, 400, "Bad Request")
		return
	}

	method, path := parts[0], parts[1]

	for {
		line, err := reader.ReadString('\n')
		if err != nil || line == "\r\n" {
			break
		}

		switch method {
		case "GET":
			writeResponse(conn, 200, fmt.Sprintf("Handling GET request for %s", path))
		case "POST":
			writeResponse(conn, 201, fmt.Sprintf("Handling POST request for %s", path))
		case "DELETE":
			writeResponse(conn, 200, fmt.Sprintf("Handling DELETE request for %s", path))

		default:
			writeResponse(conn, 405, "Method Not Allowed")
		}
	}
	log.Println("Received")

}

func writeResponse(conn net.Conn, statusCode int, body string) {
	statusText := map[int]string{
		200: "OK",
		201: "Created",
		400: "Bad Request",
		405: "Method Not Allowed",
	}[statusCode]

	fmt.Fprintf(
		conn,
		"HTTP/1.1 %d %s\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
		statusCode,
		statusText,
		len(body),
		body,
	)
}
