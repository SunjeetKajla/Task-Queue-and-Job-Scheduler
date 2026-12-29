package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

func wordCount(text string) int {
	return len(strings.Fields(text))
}

type Job struct {
	id   int
	text string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd <task1> <task2> ...")
		os.Exit(1)
	}

	argsList := os.Args[1:]
	jobs := make(chan Job, 2) // Buffer size = 2

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		
		for job := range jobs {
			fmt.Printf("  [Worker] Picked up job %d (buffer now has %d items)\n", job.id, len(jobs))
			time.Sleep(2 * time.Second)
			fmt.Printf("  [Worker] Finished job %d: %d words\n", job.id, wordCount(job.text))
		}
	}()

	for i, arg := range argsList {
		fmt.Printf("[Main] Trying to send job %d...\n", i+1)
		jobs <- Job{id: i + 1, text: arg}
		fmt.Printf("[Main] Sent job %d! (items waiting in buffer: %d/%d)\n", i+1, len(jobs), cap(jobs))
	}

	fmt.Println("[Main] All jobs queued, closing channel...")
	close(jobs)
	wg.Wait()
}
