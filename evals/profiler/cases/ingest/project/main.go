// Command ingest normalizes raw contact records, one per line.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	in := flag.String("in", "data/records.txt", "input file")
	out := flag.String("out", "data/normalized.txt", "output file")
	flag.Parse()

	start := time.Now()
	n, err := run(*in, *out)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("normalized %d records in %s\n", n, time.Since(start).Round(time.Millisecond))
}

func run(inPath, outPath string) (int, error) {
	in, err := os.Open(inPath)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	out, err := os.Create(outPath)
	if err != nil {
		return 0, err
	}
	defer out.Close()

	w := bufio.NewWriterSize(out, 1<<20)
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	n := 0
	for sc.Scan() {
		if _, err := fmt.Fprintln(w, Normalize(sc.Text())); err != nil {
			return n, err
		}
		n++
	}
	if err := sc.Err(); err != nil {
		return n, err
	}
	return n, w.Flush()
}
