package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogLZ4Independent1881(t *testing.T) {
	rng := rand.New(rand.NewSource(1881))
	for _, n := range []int{0, 1, 3, 4, 15, 16, 17, 31, 32, 33, 255, 256, 257, 65537, 1048576} {
		b := make([]byte, n)
		rng.Read(b)
		for _, seed := range []uint32{0, 1, 0xdeadbeef} {
			for _, stride := range []int{1, 3, 15, 16, 17, 63, 4096, 65536} {
				x := hcLz4z3_newXXH32(seed)
				for at := 0; at < n; {
					z := min(at+stride, n)
					x.add(b[at:z])
					at = z
					if at == n || at < 65 {
						if x.sum32() != hcLz4z3XXH32(b[:at], seed) {
							t.Fatalf("incremental n=%d at=%d seed=%x stride=%d", n, at, seed, stride)
						}
					}
					x.add(nil)
				}
				if x.sum32() != hcLz4z3XXH32(b, seed) {
					t.Fatal("final checksum")
				}
			}
		}
	}
	root := "/tmp/zs-resume/studies/1881"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name               string
		N                  int
		Indep              int
		PlainSHA, FrameSHA string
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	var combined, allPlain []byte
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			packed, e := os.ReadFile(filepath.Join(root, "data", r.Name+".lz4"))
			if e != nil {
				t.Fatal(e)
			}
			if fmt.Sprintf("%x", sha256.Sum256(packed)) != r.FrameSHA {
				t.Fatal("frame source identity")
			}
			plain, recipe, st, e := hcLz4z3AnalyzeFrames(packed, hcLz4z3Limits{})
			if e != nil {
				t.Fatal(e)
			}
			if len(plain) != r.N || fmt.Sprintf("%x", sha256.Sum256(plain)) != r.PlainSHA {
				t.Fatal("plain identity")
			}
			fns := []func(io.Writer, []byte, io.Reader, hcLz4z3Limits) error{stockLZ4ReplayFrames1881, hcLz4z3ReplayFrames}
			want := sha256.Sum256(packed)
			for i, fn := range fns {
				for _, lim := range []hcLz4z3Limits{{}, {MaxDecoded: r.N}} {
					h := sha256.New()
					if e = fn(h, recipe, bytes.NewReader(plain), lim); e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
						t.Fatalf("replay %d %v", i, e)
					}
				}
				if e = fn(io.Discard, recipe, bytes.NewReader(plain), hcLz4z3Limits{MaxDecoded: r.N - 1}); e == nil {
					t.Fatal("original frame bound lost")
				}
				if e = fn(io.Discard, recipe, bytes.NewReader(plain[:len(plain)-1]), hcLz4z3Limits{}); e == nil {
					t.Fatal("truncated source accepted")
				}
			}
			// Same selected native recipe, paired allocation and elapsed controls.
			for pair := 0; pair < 3; pair++ {
				for j := 0; j < 2; j++ {
					i := (j + pair) % 2
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					h := sha256.New()
					start := time.Now()
					e = fns[i](h, recipe, bytes.NewReader(plain), hcLz4z3Limits{})
					elapsed := time.Since(start)
					runtime.ReadMemStats(&after)
					if e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
						t.Fatalf("timed replay %d %v", i, e)
					}
					t.Logf("pair=%d arm=%d bytes=%d elapsed=%s alloc=%d stats=%+v", pair, i, r.N, elapsed, after.TotalAlloc-before.TotalAlloc, st)
				}
			}
			combined = append(combined, packed...)
			allPlain = append(allPlain, plain...)
		})
	}
	combined = append(combined, []byte("literal tail")...)
	plain, recipe, _, e := hcLz4z3AnalyzeFrames(combined, hcLz4z3Limits{})
	if e != nil || !bytes.Equal(plain, allPlain) {
		t.Fatalf("multi %v", e)
	}
	h := sha256.New()
	e = hcLz4z3ReplayFrames(h, recipe, bytes.NewReader(plain), hcLz4z3Limits{})
	want := sha256.Sum256(combined)
	if e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
		t.Fatalf("multiframe %v", e)
	}
}
