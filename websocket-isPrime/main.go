package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"math/big"
	"net"
	"os"
	"strings"
	"time"
)

const malformedLine = "{}"

type Payload struct {
	Method *string         `json:"method"` // nil => missing
	Number json.RawMessage `json:"number"`
}

type Response struct {
	Method string `json:"method"`
	Prime  bool   `json:"prime"`
}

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

		line, err := reader.ReadString('\n')
		if err != nil {
			// EOF or timeout: the client is gone or idle, so nobody to reply to.
			if err != io.EOF {
				log.Println("read error:", err)
			}
			return
		}

		prime, ok := process(strings.TrimSpace(line))
		if !ok {
			_ = writeLine(conn, []byte(malformedLine))
			return // malformed request: one bad reply, then disconnect
		}

		data, err := json.Marshal(Response{Method: "isPrime", Prime: prime})
		if err != nil {
			log.Println("marshal error:", err)
			return
		}
		if err := writeLine(conn, data); err != nil {
			log.Println("write error:", err)
			return
		}
	}
}

// process returns (isPrime, conforming). conforming=false means malformed request.
func process(msg string) (bool, bool) {
	var p Payload
	if err := json.Unmarshal([]byte(msg), &p); err != nil {
		return false, false // not JSON, not an object, or method not a string
	}
	if p.Method == nil || *p.Method != "isPrime" {
		return false, false
	}

	raw := strings.TrimSpace(string(p.Number))
	// Missing => empty. A string starts with '"', null with 'n'. Only a JSON number
	// starts with a digit or '-'.
	if raw == "" || (raw[0] != '-' && (raw[0] < '0' || raw[0] > '9')) {
		return false, false
	}

	n, ok := new(big.Int).SetString(raw, 10)
	if !ok {
		// Valid JSON number but not a plain integer (e.g. 7.5, 1e3): not prime.
		return false, true
	}
	if n.Sign() <= 0 {
		return false, true
	}
	return n.ProbablyPrime(20), true
}

func writeLine(conn net.Conn, data []byte) error {
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := conn.Write(append(data, '\n'))
	return err
}
