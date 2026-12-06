package main

import (
	"bufio"
	"encoding/binary"
	"io"
	"log"
	"math"
	"net"
	"os"
	"time"
)

type Asset struct {
	Time  int32
	Price int32
}

const (
	frameSize = 9
)

type Session struct {
	History []Asset
	Track   map[int32]struct{}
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

	session := Session{
		Track: make(map[int32]struct{}),
	}

	reader := bufio.NewReader(conn)
	frame := make([]byte, frameSize)

	for {
		//_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		_, err := io.ReadFull(reader, frame)
		if err != nil {
			if err != io.EOF && err != io.ErrUnexpectedEOF {
				log.Printf("read error: %v", err)
			}
			return
		}
		cmd := frame[0]
		sectionA := int32(binary.BigEndian.Uint32(frame[1:5]))
		sectionB := int32(binary.BigEndian.Uint32(frame[5:]))

		switch cmd {
		case 'I':
			// Insert operation
			if _, exists := session.Track[sectionA]; exists {
				// Duplicate timestamp handling
				return
			}
			session.History = append(session.History, Asset{Time: sectionA, Price: sectionB})
			session.Track[sectionA] = struct{}{}

		case 'Q':
			// Query operation
			result := session.Query(sectionA, sectionB)
			err = writeBinaryReply(conn, result)
			if err != nil {
				return
			}
		default:
			// undefined behaviour
			return

		}

	}
}

func (s *Session) Query(minTime, maxTime int32) int32 {
	if minTime > maxTime || len(s.History) == 0 {
		return 0
	}

	var total int64
	var count int64

	for _, asset := range s.History {
		if asset.Time >= minTime && asset.Time <= maxTime {
			total += int64(asset.Price)
			count++
		}
	}

	if count == 0 {
		return 0
	}

	rounded := math.Round(float64(total) / float64(count))
	if rounded < math.MinInt32 {
		return math.MinInt32
	}
	return int32(rounded)
}

func writeBinaryReply(conn net.Conn, value int32) error {
	var resp [4]byte

	binary.BigEndian.PutUint32(resp[:4], uint32(value))

	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := conn.Write(resp[:])
	return err
}
