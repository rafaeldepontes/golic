package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

func main() {
	var files []string
	var toIgnore string
	scanner := bufio.NewScanner(os.Stdin)

	print("To ignore (use commas, e.g. .sql, node_modules): ")
	if scanner.Scan() {
		toIgnore += scanner.Text()
	}

	ignoreExts, ignoreDirs := parseIgnore(toIgnore)
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()

		if d.IsDir() {
			if _, has := ignoreDirs[name]; has {
				return filepath.SkipDir
			}
			return nil
		}

		if _, has := ignoreExts[filepath.Ext(name)]; has {
			return nil
		}

		if !isTextFile(path) {
			return nil
		}

		files = append(files, path)
		return nil
	})
	if err != nil {
		panic(err)
	}

	var total uint64
	var wg sync.WaitGroup

	workers := runtime.NumCPU() - 1
	jobs := make(chan string)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				countLines(path, &total)
			}
		}()
	}

	for _, f := range files {
		jobs <- f
	}
	close(jobs)
	wg.Wait()

	println("Total lines: ", total)
}

func countLines(path string, c *uint64) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao abrir arquivo %s: %v\n", path, err)
		return
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	var count uint64

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Fprintf(os.Stderr, "erro lendo arquivo %s: %v\n", path, err)
			return
		}

		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "//") {
			count++
		}

		if err == io.EOF {
			break
		}
	}

	atomic.AddUint64(c, count)
}

func parseIgnore(input string) (exts map[string]struct{}, dirs map[string]struct{}) {
	exts = map[string]struct{}{
		".exe": {}, ".bin": {}, ".dll": {}, ".so": {}, ".out": {}, ".map": {}, ".md": {}, ".gitignore": {},
	}
	dirs = map[string]struct{}{
		".git": {}, "logs": {}, "bin": {}, "target": {}, "public": {},
	}

	for _, item := range strings.Split(input, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		if strings.HasPrefix(item, ".") {
			exts[item] = struct{}{}
		} else {
			dirs[item] = struct{}{}
		}
	}
	return
}

func isTextFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return false
	}

	buf = buf[:n]

	if bytes.IndexByte(buf, 0) != -1 {
		return false
	}

	return true
}
