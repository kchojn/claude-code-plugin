// Command gen writes sample contact records to data/records.txt.
package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
)

func main() {
	if err := os.MkdirAll("data", 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("data/records.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	first := []string{"Ada", "Grace", "Alan", "Edsger", "Barbara", "Donald"}
	last := []string{"Lovelace", "Hopper", "Turing", "Dijkstra", "Liskov", "Knuth"}
	seps := []string{"  ", " | ", " ;  ", "\t", ", "}
	r := rand.New(rand.NewPCG(1, 2))
	w := bufio.NewWriter(f)
	for i := range 200_000 {
		a, b := first[r.IntN(len(first))], last[r.IntN(len(last))]
		s := seps[r.IntN(len(seps))]
		fmt.Fprintf(w, "  %s%s%s%s<%s.%d@example.test>%s(+48) %09d\n", a, s, b, s, b, i, s, r.IntN(1_000_000_000))
	}
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
}
