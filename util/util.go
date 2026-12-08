package util

import (
	"bytes"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func GetInputPath(day string) string {
	_, callerFile, _, ok := runtime.Caller(1)
	if !ok {
		log.Fatal("could not get caller path")
	}
	return filepath.Join(filepath.Dir(callerFile), day+".txt")
}

func StreamBytes(path string, fn func(chunk []byte) bool) {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Fatal(err)
		}
	}()
	buf := make([]byte, 64*1024)
	for {
		n, err := file.Read(buf)
		if n > 0 {
			if !fn(buf[:n]) {
				return
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			log.Fatal(err)
		}
	}
}

func ReadLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	data = bytes.Trim(data, "\r\n")
	if len(data) == 0 {
		return nil
	}
	rawLines := bytes.Split(data, []byte("\n"))
	lines := make([]string, len(rawLines))
	for i, rawLine := range rawLines {
		lines[i] = string(bytes.Trim(rawLine, "\r\n"))
	}
	return lines
}

func StreamLines(path string, fn func(line []byte) bool) {
	var carry []byte
	terminated := false
	StreamBytes(path, func(chunk []byte) bool {
		data := chunk
		if len(carry) > 0 {
			carry = append(carry, chunk...)
			data = carry
		}

		for {
			idx := bytes.IndexByte(data, '\n')
			if idx == -1 {
				break
			}

			line := bytes.TrimSuffix(data[:idx], []byte{'\r'})
			if !fn(line) {
				terminated = true
				return false
			}
			data = data[idx+1:]
		}

		// Save any leftover partial line into carry without allocating a new backing array
		carry = append(carry[:0], data...)
		return true
	})

	if len(carry) > 0 && !terminated {
		line := bytes.TrimSuffix(carry, []byte{'\r'})
		fn(line)
	}
}
