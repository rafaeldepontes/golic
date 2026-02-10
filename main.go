package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

func main() {
	var files []string

	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}

		return nil
	})
	if err != nil {
		panic(err)
	}

	var total uint64
	var wg sync.WaitGroup

	for i := range len(files) {
		wg.Add(1)
		go countLines(files[i], &total, &wg)
	}

	wg.Wait()
	println("Total lines: ", total)
}

func countLines(path string, count *uint64, wg *sync.WaitGroup) {
	defer wg.Done()

	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	buffer := make([]byte, 4096)
	bLen := 0
	read := 0
	for {
		n, err := f.Read(buffer[bLen:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			panic(err)
		}
		bLen += n

		for {
			idx := bytes.IndexByte(buffer[read:bLen], '\n')
			if idx == -1 {
				break
			}

			line := buffer[read : read+idx]
			read += idx + 1

			if !bytes.HasPrefix(bytes.TrimSpace(line), []byte("//")) {
				atomic.AddUint64(count, 1)
			}
		}

		copy(buffer, buffer[read:bLen])
		bLen -= read
		read = 0
	}

	if bLen > 0 {
		if !bytes.HasPrefix(bytes.TrimSpace(buffer[:bLen]), []byte("//")) {
			atomic.AddUint64(count, 1)
		}
	}
}
