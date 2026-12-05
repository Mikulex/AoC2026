package aoc

import (
	"os"
	"path/filepath"
	"runtime"
)

func SingleLine(name string) string {
	_, thisFile, _, ok := runtime.Caller(1)
	if !ok {
		panic("failed to read file")
	}
	file, _ := os.ReadFile(filepath.Join(filepath.Dir(thisFile), name))
	return string(file)
}
