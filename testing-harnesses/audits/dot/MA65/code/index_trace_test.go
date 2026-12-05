package main

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestMA65IndexTrace(t *testing.T) {
	file := os.Getenv("MA65_INDEX_OUT")
	if file == "" {
		t.Skip("optional native index receipt")
	}
	var mu sync.Mutex
	var rows []string
	row := func(kind byte, sha [32]byte, size int64) {
		mu.Lock()
		rows = append(rows, fmt.Sprintf("%c %x %d", kind, sha, size))
		mu.Unlock()
	}
	old := ma65Observe
	observe := func(event byte, e *rgEval, ids []int32) {
		if event == 'A' && e.g.xidx != nil {
			c := e.g.xidx
			c.mu.Lock()
			row('Q', [32]byte{}, c.budget)
			for _, sha := range c.order {
				row('I', sha, c.m[sha].cost)
			}
			c.mu.Unlock()
			ma65IndexTrace = row
		}
		if event == 'Z' {
			ma65IndexTrace = nil
		}
	}
	// TestMA65NativePublication owns its timing helper, so the instrumented test
	// binary chains this side recorder through the trace-only hook below.
	ma65TraceObserver = observe
	defer func() { ma65Observe, ma65TraceObserver, ma65IndexTrace = old, nil, nil }()
	TestMA65NativePublication(t)
	f, err := os.Create(file)
	mustOK(t, err)
	for _, r := range rows {
		_, err = fmt.Fprintln(f, r)
		mustOK(t, err)
	}
	mustOK(t, f.Close())
}
