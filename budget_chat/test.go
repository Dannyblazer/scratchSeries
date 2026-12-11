// package test

// import (
// 	"bufio"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// 	"os"
// 	"strings"
// 	"time"
// )

// func main() {
// 	addr := os.Getenv("ADDR")
// 	if addr == "" {
// 		addr = "localhost:8000"
// 	}

// 	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
// 	if err != nil {
// 		log.Fatal("connect error:", err)
// 	}
// 	defer conn.Close()

// 	log.Println("connected to", addr)

// 	// Read server lines continuously in a background goroutine.
// 	done := make(chan struct{})
// 	go func() {
// 		defer close(done)
// 		serverReader := bufio.NewReader(conn)
// 		for {
// 			line, err := serverReader.ReadString('\n')
// 			if err != nil {
// 				if err != io.EOF {
// 					log.Println("server read error:", err)
// 				}
// 				return
// 			}
// 			fmt.Print(line)
// 		}
// 	}()

// 	// Send each line typed on stdin to the server.
// 	input := bufio.NewScanner(os.Stdin)
// 	for input.Scan() {
// 		text := strings.TrimRight(input.Text(), "\r\n")
// 		if _, err := fmt.Fprintln(conn, text); err != nil {
// 			log.Println("write error:", err)
// 			return
// 		}
// 	}

// 	if err := input.Err(); err != nil {
// 		log.Println("stdin error:", err)
// 	}

// 	// Close write half so the server sees EOF while still flushing final reads.
// 	if tcpConn, ok := conn.(*net.TCPConn); ok {
// 		_ = tcpConn.CloseWrite()
// 	}
// 	<-done
// }
