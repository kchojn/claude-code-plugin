package main

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func summarize(r io.Reader) (map[string]int64, error) {
	totals := make(map[string]int64)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), ",")
		if len(fields) != 3 {
			return nil, fmt.Errorf("bad line: want 3 fields, got %d", len(fields))
		}
		units, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return nil, err
		}
		price, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return nil, err
		}
		// Accumulate the sale value for its region.
		value := units * price
		totals[fields[0]] += value
	}
	return totals, sc.Err()
}

func printTotals(w io.Writer, totals map[string]int64) {
	for _, region := range slices.Sorted(maps.Keys(totals)) {
		fmt.Fprintf(w, "%-8s %d.%02d\n", region, totals[region]/100, totals[region]%100)
	}
}
