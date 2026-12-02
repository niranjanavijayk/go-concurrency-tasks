// Question 1: Concurrent File Processing System
// Concepts: goroutines, functions, slices, sync.WaitGroup
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// processed counts finished files. It is updated by many goroutines,
// so it is incremented with an atomic operation (race-free).
var processed int32

// processFile simulates processing a single file.
func processFile(fileName string) {
	fmt.Printf("[START]    Processing %s\n", fileName)

	// Simulate work: roughly 1 to 2 seconds, different for each file.
	time.Sleep(time.Duration(1000+(len(fileName)*60)) * time.Millisecond)

	fmt.Printf("[COMPLETE] Finished   %s\n", fileName)
	atomic.AddInt32(&processed, 1)
}

func main() {
	files := []string{
		"report.pdf",
		"invoice.docx",
		"photo.png",
		"data.csv",
		"notes.txt",
		"presentation.pptx",
		"backup.zip",
		"video.mp4",
		"audio.mp3",
		"config.json",
		"summary.xlsx",
		"logo.svg",
	}

	fmt.Println("=== Concurrent File Processing System ===")
	fmt.Printf("Files queued: %d\n\n", len(files))

	start := time.Now()
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1) // register BEFORE starting the goroutine
		go func(name string) {
			defer wg.Done() // always signal completion
			processFile(name)
		}(file) // pass file as argument so each goroutine gets its own copy
	}

	wg.Wait() // block until every file is processed

	fmt.Println("\n-----------------------------------------")
	fmt.Printf("Total files processed : %d\n", atomic.LoadInt32(&processed))
	fmt.Printf("Total time taken      : %.1fs (sequentially this would take ~%ds)\n",
		time.Since(start).Seconds(), sequentialEstimate(files))
}

// sequentialEstimate only exists to show the benefit of concurrency.
func sequentialEstimate(files []string) int {
	total := 0
	for _, f := range files {
		total += 1000 + len(f)*60
	}
	return total / 1000
}
