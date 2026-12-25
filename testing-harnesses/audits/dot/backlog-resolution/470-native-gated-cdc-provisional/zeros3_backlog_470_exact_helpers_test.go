package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

// Exact declarations from owner zeros3_test.go blob 18d0de6c58ca90c70290ce448a88396c1c9fd157.
func newBucketStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if err := store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	return store, dir
}

// Exact declaration from owner zeros3_df57_test.go blob 8c851ee1e3d5270a8e3257bb3f81c189590d63b6.
func df57Body(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 57))
	b := make([]byte, n)
	for i := 0; i < n; i += 8 {
		v := r.Uint64()
		for j := 0; j < 8 && i+j < n; j++ {
			b[i+j] = byte(v >> (8 * j))
		}
	}
	return b
}

// Exact irregularReader declaration from owner zeros3_test.go.
type irregularReader struct {
	r io.Reader
	i int
}

var irregularReadSizes = []int{1, 7, 4096, 3, 65537, 100000, 2, 32768, 262145, 5}

func (ir *irregularReader) Read(p []byte) (int, error) {
	n := irregularReadSizes[ir.i%len(irregularReadSizes)]
	ir.i++
	if n > len(p) {
		n = len(p)
	}
	return ir.r.Read(p[:n])
}

// df58Corpus builds the inputs afresh; nothing is retained between tests.
func df58Corpus() map[string][]byte {
	const n = 8 << 20
	m := map[string][]byte{"random": df57Body(58, n), "zeros": bytes.Repeat([]byte{0}, n)}
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		panic(err)
	}
	m["source"] = bytes.Repeat(src, n/len(src)+1)[:n]
	exe := os.Getenv("DF58_CORPUS_EXE")
	if exe == "" {
		exe, _ = os.Executable()
	}
	if bin, err := os.ReadFile(exe); err == nil && len(bin) > 0 {
		m["exe"] = bytes.Repeat(bin, n/len(bin)+1)[:n]
	}
	// Structured periodic records: a counter in a fixed 96-byte layout.
	per := make([]byte, 0, n+96)
	for i := 0; len(per) < n; i++ {
		per = fmt.Appendf(per, "%08d,sensor-%03d,%016x,ok,%-40s\n", i, i%97, uint64(i)*0x9e3779b97f4a7c15, "z")
	}
	m["periodic"] = per[:n]
	return m
}

// df58Reader yields fixed-size reads and counts calls.
type df58Reader struct {
	r     io.Reader
	n     int
	calls int
}

func (f *df58Reader) Read(p []byte) (int, error) {
	f.calls++
	if f.n > 0 && len(p) > f.n {
		p = p[:f.n]
	}
	return f.r.Read(p)
}
