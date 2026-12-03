//go:build f16cost

package main

// TestF16Dump writes the exact inputs of a cost run (same order, keys and bytes as f16Inputs) as one
// stream for external controls: per object "key\tlength\n" followed by the bytes.
// Env: F16_CORPUS, F16_FAMILY as for TestF16Cost, F16_DUMP output path.

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestF16Dump(t *testing.T) {
	out := os.Getenv("F16_DUMP")
	if out == "" {
		t.Skip("set F16_DUMP")
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	w := bufio.NewWriterSize(f, 1<<20)
	for _, p := range f16Inputs(t) {
		b := p.bytes(t)
		fmt.Fprintf(w, "%s\t%d\n", p.key, len(b))
		w.Write(b)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
