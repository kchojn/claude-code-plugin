// Command report prints sales totals per region from a CSV file.
package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	in := flag.String("in", "data/sales.csv", "input CSV: region,units,unit_cents")
	flag.Parse()

	f, err := os.Open(*in)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	totals, err := summarize(f)
	if err != nil {
		log.Fatal(err)
	}
	printTotals(os.Stdout, totals)
}
