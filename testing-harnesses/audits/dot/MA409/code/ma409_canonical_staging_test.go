package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma409Prepare(t testing.TB, n int) (*rgGraph, *rgNode, [][]byte) {
	t.Helper()
	l := newAuthLab(t)
	f, e := os.Create(filepath.Join(t.TempDir(), "canonical-fixture"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { f.Close() })
	man := manifestV1{}
	contents := make([][]byte, n)
	for i := range contents {
		size := 64 << 10
		if i%9 == 0 {
			size = 128 << 10
		}
		b := b7Rand(uint64(409+i), size)
		contents[i] = b
		sum := sha256.Sum256(b)
		if _, e := f.Write(b); e != nil {
			t.Fatal(e)
		}
		man.Chunks = append(man.Chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(b))})
		man.TotalLength += int64(len(b))
	}
	return &rgGraph{s: l.s}, &rgNode{obj: &authObj{man: man}, canon: &repCanon{File: f, Size: man.TotalLength}}, contents
}
func TestMA409CanonicalStaging(t *testing.T) {
	for _, n := range []int{1, 38, 96} {
		for _, v := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/%t", n, v), func(t *testing.T) {
				g, node, src := ma409Prepare(t, n)
				run := g.ma409Original
				if v {
					run = g.canonMaterialize
				}
				c := node.obj.man.Chunks[0]
				sum, _ := decodeHexSHA256(c.SHA256)
				batch := g.s.newCASBatch()
				defer batch.Abort()
				if _, e := batch.Add(src[0]); e != nil {
					t.Fatal(e)
				}
				if e := batch.Flush(); e != nil {
					t.Fatal(e)
				}
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				now := time.Now()
				if e := run(node); e != nil {
					t.Fatal(e)
				}
				elapsed := time.Since(now)
				runtime.ReadMemStats(&z)
				t.Logf("MA409 native chunks %d reused %t allocations_B %d elapsed_us %d", n, v, z.TotalAlloc-a.TotalAlloc, elapsed.Microseconds())
				if g.canonSt.Materialized != 1 {
					t.Fatal("missing materialization completion")
				}
				for i, r := range node.obj.man.Chunks {
					sum, _ := decodeHexSHA256(r.SHA256)
					b, e := g.s.casRead(sum)
					if e != nil || !bytes.Equal(b, src[i]) {
						t.Fatal(i, e)
					}
				}
				if int64(len(src[0])) != c.Length || sha256.Sum256(src[0]) != sum {
					t.Fatal("fixture verification")
				}
			})
		}
	}
	g, node, src := ma409Prepare(t, 2)
	expected := sha256.Sum256(src[0])
	patch := bytes.Clone(src[0])
	patch[123] ^= 42
	if _, e := node.canon.File.WriteAt(patch, 0); e != nil {
		t.Fatal(e)
	}
	if e := g.canonMaterialize(node); !errors.Is(e, errAuthMismatch) {
		t.Fatalf("expected mismatch, got %v", e)
	}
	if _, e := g.s.casStat(expected); !os.IsNotExist(e) {
		t.Fatal("wrong target was staged", e)
	}
}

var ma409Buf []byte

func BenchmarkMA409CanonicalScratch(b *testing.B) {
	for _, n := range []int{64, 512} {
		for _, v := range []bool{false, true} {
			b.Run(fmt.Sprintf("rows%d/reuse%t", n, v), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					var scratch []byte
					for i := range n {
						z := 64 << 10
						if i%9 == 0 {
							z = 128 << 10
						}
						if !v || cap(scratch) < z {
							scratch = make([]byte, z)
						}
						ma409Buf = scratch[:z]
					}
				}
				ma409Buf = nil
			})
		}
	}
}
