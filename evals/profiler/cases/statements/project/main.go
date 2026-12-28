// Command render builds account statements and writes them as JSON lines.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

func main() {
	workers := flag.Int("workers", 8, "number of workers")
	jobs := flag.Int("jobs", 60000, "number of statements to render")
	out := flag.String("out", os.DevNull, "output file")
	flag.Parse()
	if *workers < 1 {
		log.Fatal("workers must be at least 1")
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	start := time.Now()
	written := renderAll(f, *jobs, *workers)
	elapsed := time.Since(start)
	fmt.Printf("workers=%d statements=%d bytes=%d elapsed=%s rate=%.0f/s\n",
		*workers, *jobs, written, elapsed.Round(time.Millisecond), float64(*jobs)/elapsed.Seconds())
}

func renderAll(w io.Writer, jobs, workers int) int64 {
	sink := NewSink(w)
	queue := make(chan int, workers*2)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for id := range queue {
				if err := sink.Write(buildStatement(id)); err != nil {
					log.Printf("statement %d: %v", id, err)
				}
			}
		})
	}
	for id := range jobs {
		queue <- id
	}
	close(queue)
	wg.Wait()
	return sink.Written()
}
