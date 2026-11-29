package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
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
	contentLength := 0

	for {
		line, err := reader.ReadString('\n')
		if err != nil || line == "\r\n" {
			break
		}

		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed == "" {
			break
		}

		if name, val, ok := strings.Cut(trimmed, ":"); ok {
			if strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
				n, err := strconv.Atoi(strings.TrimSpace(val))
				if err != nil || n < 0 {
					writeResponse(conn, 400, "invalid Content-Length")
					return
				}
				contentLength = n
			}
		}
	}

	const maxBodyByte = 1 << 20 // 1 MiB
	if contentLength > maxBodyByte {
		writeResponse(conn, 400, "request body is too large")
		return
	}

	var body []byte
	if contentLength > 0 {
		body = make([]byte, contentLength)
		if _, err := io.ReadFull(reader, body); err != nil {
			writeResponse(conn, 400, "incomplete request body")
			return
		}
	}

	if method == "POST" {
		writeResponse(conn, 201, fmt.Sprintf("Handling POST request for %s", path))
	} else {
		writeResponse(conn, 405, "Method Not Allowed")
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
