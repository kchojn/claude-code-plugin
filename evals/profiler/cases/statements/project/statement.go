package main

import "strconv"

const linesPerStatement = 120

type Line struct {
	SKU      string   `json:"sku"`
	Quantity int      `json:"quantity"`
	Cents    int64    `json:"cents"`
	Tags     []string `json:"tags"`
}

type Statement struct {
	ID       int    `json:"id"`
	Customer string `json:"customer"`
	Currency string `json:"currency"`
	Lines    []Line `json:"lines"`
}

var lineTags = []string{"retail", "domestic", "standard"}

func buildStatement(id int) Statement {
	lines := make([]Line, linesPerStatement)
	for i := range lines {
		lines[i] = Line{
			SKU:      "SKU-0000",
			Quantity: 1 + (id+i)%7,
			Cents:    int64(199 + (id*31+i*17)%10000),
			Tags:     lineTags,
		}
	}
	return Statement{ID: id, Customer: "customer-" + strconv.Itoa(id%500), Currency: "EUR", Lines: lines}
}
