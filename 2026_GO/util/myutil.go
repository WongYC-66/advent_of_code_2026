package myutil

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func ReadFile(fileName string) string {
	currentPath, err := os.Getwd()
	Check(err)

	targetFilePath := filepath.Join(currentPath, fileName)

	dat, err := os.ReadFile(targetFilePath)
	Check(err)

	return string(dat)
}

func Timer(name string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("[%s]: %s\n", name, time.Since(start))
	}
}
