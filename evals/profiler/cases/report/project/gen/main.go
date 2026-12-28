// Command gen writes sample sales to data/sales.csv.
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
	f, err := os.Create("data/sales.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	regions := []string{"north", "south", "east", "west", "central"}
	r := rand.New(rand.NewPCG(3, 4))
	w := bufio.NewWriter(f)
	for range 2_000_000 {
		fmt.Fprintf(w, "%s,%d,%d\n", regions[r.IntN(len(regions))], 1+r.IntN(20), 100+r.IntN(9900))
	}
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
}
