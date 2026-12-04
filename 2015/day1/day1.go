package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

const inputFileName = "day1.txt"

func main() {
	_, callerFile, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(callerFile), inputFileName)
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	buf := make([]byte, 64*1024)

	floor := 0
	firstPosBasement := 0

	for {
		n, err := file.Read(buf)
		for pos, b := range buf[:n] {
			switch b {
			case '(':
				floor++
			case ')':
				floor--
			}

			if floor == -1 && firstPosBasement == 0 {
				firstPosBasement = pos + 1
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			log.Fatal(err)
		}
	}

	fmt.Println(floor, firstPosBasement)
}
