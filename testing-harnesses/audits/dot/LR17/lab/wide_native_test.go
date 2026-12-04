package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

var lr17WideShape = lr17NativeShape{"wide", 512, 3, 32 << 20}

func TestLR17MakeWide(t *testing.T) {
	root := os.Getenv("LR17_WIDE_GENERATE")
	if root == "" {
		t.Skip("explicit wide fixture directory required")
	}
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal(e)
	}
	lr17NativeFixture(t, root+"/wide", lr17WideShape)
}
func TestLR17WideNative(t *testing.T) {
	s := lr17Open(t, lr17WideShape)
	p, e := s.planBundleSnapshot(ma27Target)
	if e != nil {
		t.Fatal(e)
	}
	if p.occurrences < 100000 {
		t.Fatalf("too few native rows: %d", p.occurrences)
	}
	h := sha256.New()
	st, e := s.exportBundle(ma27Target, h, false)
	if e != nil {
		t.Fatal(e)
	}
	if p.occurrences != st.ChunkOccurrences || int64(len(p.plan)) != st.UniqueChunks {
		t.Fatal("wide counts")
	}
	fmt.Printf("LR17W %x %x %d %d %d\n", h.Sum(nil), lr17Digest(p.plan), st.BundleBytes, st.ChunkOccurrences, st.UniqueChunks)
}
func BenchmarkLR17Wide(b *testing.B) {
	s := lr17Open(b, lr17WideShape)
	for _, mode := range []string{"plan", "full"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if mode == "plan" {
					if _, e := s.planBundleSnapshot(ma27Target); e != nil {
						b.Fatal(e)
					}
				} else {
					if _, e := s.exportBundle(ma27Target, io.Discard, false); e != nil {
						b.Fatal(e)
					}
				}
			}
		})
	}
}
