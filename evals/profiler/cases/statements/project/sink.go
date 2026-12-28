package main

import (
	"encoding/json"
	"io"
	"sync"
)

var mu sync.Mutex

// Sink serializes statements to one shared writer.
type Sink struct {
	enc     *json.Encoder
	counter *countingWriter
}

type countingWriter struct {
	w io.Writer
	n int64
}

func NewSink(w io.Writer) *Sink {
	c := &countingWriter{w: w}
	return &Sink{enc: json.NewEncoder(c), counter: c}
}

func (s *Sink) Write(st Statement) error {
	mu.Lock()
	defer mu.Unlock()
	return s.enc.Encode(st)
}

func (s *Sink) Written() int64 {
	mu.Lock()
	defer mu.Unlock()
	return s.counter.n
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
