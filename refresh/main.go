package main

import (
	"fmt"
	"strings"
)

func main() {

	var t interface {
		talk() string
	}

	t = martian{}
	fmt.Println(t.talk())

	t = laser(5)
	fmt.Println(t.talk())

	new := new{}

	fmt.Println(new.talk())

}

type martian struct{}

func (m martian) talk() string {
	return "nack nack"
}

type laser int

func (l laser) talk() string {
	return strings.Repeat("pew ", int(l))
}

type talk interface {
	talk() string
}

type new struct {
	martian
}
