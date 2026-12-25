package main

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type pace521Link struct {
	mu          sync.Mutex
	enabled     atomic.Bool
	gets, bytes atomic.Int64
}
type pace521Writer struct {
	http.ResponseWriter
	link *pace521Link
}

func (w pace521Writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w pace521Writer) Write(b []byte) (int, error) {
	total := 0
	for total < len(b) {
		n := min(32<<10, len(b)-total)
		w.link.mu.Lock()
		time.Sleep(time.Duration(float64(n) / float64(8<<20) * float64(time.Second)))
		m, e := w.ResponseWriter.Write(b[total : total+n])
		w.link.mu.Unlock()
		w.link.bytes.Add(int64(m))
		total += m
		if e != nil {
			return total, e
		}
		if m != n {
			return total, fmt.Errorf("short local fixture write")
		}
	}
	return total, nil
}
func (w pace521Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
