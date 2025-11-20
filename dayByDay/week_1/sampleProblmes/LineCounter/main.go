package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var (
	result          = make(map[string]int)
	path    *string = flag.String("path", "./", "path to the dir/file")
	worker  *int    = flag.Int("worker", runtime.NumCPU(), "number of Parallel worker")
	absPath *bool   = flag.Bool("abs", false, "prints absolute path")
)

// pipeline approach
// find file -> send to counter -> send to result
func main() {
	flag.Parse()

	fmt.Printf("Starting To Count Lines from %s\n", *path)

	pathPipe := make(chan string, *worker/2)
	infoPipe := make(chan fileInfo, *worker/2)

	wg := new(sync.WaitGroup)

	wg.Add(1)
	go findAllFilePaths(*path, pathPipe, wg)
	for range *worker {
		wg.Add(1)
		go countLines(infoPipe, pathPipe, wg)
	}
	wg.Add(1)
	go collector(infoPipe, wg)

	wg.Wait()
	for k, v := range result {
		fmt.Println(k, v)
	}
}

type fileInfo struct {
	fileName string
	count    int
}

func collector(fileLineCountSender <-chan fileInfo, wg *sync.WaitGroup) {
	defer wg.Done()
	for fileIn := range fileLineCountSender {
		// result[fileIn.fileName] = fileIn.count
		if *absPath {
			fmt.Println(fileIn.fileName, fileIn.count)
		} else {
			fmt.Println(filepath.Base(fileIn.fileName), fileIn.count)
		}
	}
}

func countLines(fileLineCountSender chan<- fileInfo, filePathReciver <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(fileLineCountSender)
	for filepath := range filePathReciver {
		b, err := os.ReadFile(filepath)
		if err != nil {
			log.Printf("Error reading %s: %v", filepath, err)
			continue
		}
		fileLineCountSender <- fileInfo{filepath, len(strings.Split(string(b), "\n"))}
	}
}

func findAllFilePaths(path string, filepathChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(filepathChan)
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			log.Printf("Error walking %s: %v", p, err)
			return nil
		}
		if !info.IsDir() {
			abs, _ := filepath.Abs(p)
			filepathChan <- abs
		}
		return nil
	})
	if err != nil {
		log.Printf("Error walking path %s: %v", path, err)
	}
}
