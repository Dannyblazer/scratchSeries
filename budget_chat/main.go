package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	outboxSize = 64 // buffered messages per client before we consider it stalled
	maxNameLen = 24 // spec requires accepting at least 16
	maxLineLen = 64 * 1024
)

type Client struct {
	conn net.Conn
	name string
	out  chan string // everything destined for this client's socket
}

type Room struct {
	mu      sync.Mutex
	clients map[string]*Client // joined clients only
}

func NewRoom() *Room {
	return &Room{clients: make(map[string]*Client)}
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

	room := NewRoom()
	for {
		conn, err := listen.Accept()
		if err != nil {
			log.Println("unable to accept connection: ", err)
			time.Sleep(50 * time.Millisecond)
			continue
		}
		go handleConn(conn, room)
	}
}

func handleConn(conn net.Conn, room *Room) {
	c := &Client{conn: conn, out: make(chan string, outboxSize)}

	// Writer goroutine: the only code that writes to this socket.
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		for msg := range c.out {
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if _, err := fmt.Fprintf(conn, "%s\n", msg); err != nil {
				conn.Close() // unblocks the reader below, which triggers cleanup
				return
			}
		}
	}()

	joined := false
	defer func() {
		if joined {
			room.leave(c) // removes from registry, announces departure
		}
		close(c.out) // safe: nobody can send to c.out once it's out of the registry
		<-writerDone // let queued messages flush before closing
		conn.Close()
	}()

	c.out <- "Welcome to budgetchat! What shall I call you?"

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 4096), maxLineLen)

	// First line: the name.
	if !scanner.Scan() {
		return
	}
	name := scanner.Text() // Scanner already strips "\n" and a trailing "\r"
	if !validName(name) {
		c.out <- "Illegal name."
		return
	}
	c.name = name
	if !room.join(c) {
		c.out <- "Name already in use."
		return
	}
	joined = true

	// Everything after the name is a chat message.
	for scanner.Scan() {
		msg := scanner.Text()
		if msg == "" {
			continue
		}
		room.broadcast(c, "["+c.name+"] "+msg)
	}
	// Scan returned false: EOF, read error, or an over-long line. All mean "leave".
}

func validName(name string) bool {
	if len(name) < 1 || len(name) > maxNameLen {
		return false
	}
	for i := 0; i < len(name); i++ {
		ch := name[i]
		isAlnum := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
		if !isAlnum {
			return false
		}
	}
	return true
}

// join registers c and does the presence list + announcement in ONE lock hold,
// so no one can join or leave between the snapshot and the insert.
func (r *Room) join(c *Client) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.clients[c.name]; exists {
		return false
	}

	names := make([]string, 0, len(r.clients))
	for name := range r.clients {
		names = append(names, name)
	}
	// Queued before c is visible to broadcasters, so it is always c's first message.
	c.out <- "* The room contains: " + strings.Join(names, ", ")

	r.clients[c.name] = c
	r.broadcastLocked(c, "* "+c.name+" has entered the room")
	return true
}

func (r *Room) leave(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.clients[c.name] != c {
		return
	}
	delete(r.clients, c.name)
	r.broadcastLocked(c, "* "+c.name+" has left the room")
}

func (r *Room) broadcast(from *Client, msg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.broadcastLocked(from, msg)
}

// broadcastLocked requires r.mu to be held. It never blocks.
func (r *Room) broadcastLocked(from *Client, msg string) {
	for _, other := range r.clients {
		if other == from {
			continue
		}
		select {
		case other.out <- msg:
		default:
			// Outbox full: this client isn't reading. Drop it rather than
			// stall the room. Closing the conn makes its reader exit and clean up.
			other.conn.Close()
		}
	}
}
