package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func ma98Indexes(t testing.TB) []string {
	f, e := filepath.Glob(filepath.Join(os.Getenv("MA98_INDEXES"), "*.bin"))
	if len(f) == 0 || e != nil {
		t.Fatal("no physical indexes", e)
	}
	return f
}
func TestMA98NativeIndexes(t *testing.T) {
	h := sha256.New()
	f := ma98Indexes(t)
	var sizes int
	for _, p := range f {
		x := ma98read(t, p)
		n, c := ma98SkipCmp(t, x, repTCStruct, repTCLimits{}, 0, 0, 0)
		if n != len(x) {
			t.Fatal(p, n, len(x))
		}
		for _, lim := range []repTCLimits{{MaxValues: 7}, {MaxDepth: 2}, {MaxContainer: 13}} {
			ma98SkipCmp(t, x, repTCStruct, lim, 0, 0, 0)
		}
		fmt.Fprintf(h, "%s:%d:%d:%x;", filepath.Base(p), n, c, sha256.Sum256(x))
		sizes += len(x)
	}
	t.Logf("native indexes=%d bytes=%d exact=%x", len(f), sizes, h.Sum(nil))
}
func BenchmarkMA98Indexes(b *testing.B) {
	var blocks [][]byte
	var sum int
	for _, n := range ma98Indexes(b) {
		x := ma98read(b, n)
		blocks = append(blocks, x)
		sum += len(x)
	}
	b.ReportAllocs()
	b.SetBytes(int64(sum))
	for b.Loop() {
		for _, h := range blocks {
			r := repTCNewReader(h, repTCLimits{})
			if e := r.Skip(repTCStruct); e != nil {
				b.Fatal(e)
			}
			ma98Sink += r.pos
		}
	}
}
