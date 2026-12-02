package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Color int

const (
	red Color = iota
	orange
	yellow
	green
	blue
	violet
)

func color(s string) Color {
	switch s {
	case "r":
		return red
	case "o":
		return orange
	case "y":
		return yellow
	case "g":
		return green
	case "b":
		return blue
	case "v":
		return violet
	default:
		panic("not found")
	}
}

func (c Color) dist(other Color) int {
	if other <= c {
		return 6 - int(c) + int(other)
	} else {
		return int(other) - int(c)
	}
}

func main() {
	_, thisFile, _, _ := runtime.Caller(0)
	file, _ := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "input.txt"))
	input := strings.Split(strings.Trim(string(file), "\r\n"), "")
	sum := 0
	var current Color = red
	for _, s := range input {
		sum += current.dist(color(s))
		fmt.Println(s, current.dist(color(s)))
		current = color(s)
	}

	fmt.Println(sum)
}
