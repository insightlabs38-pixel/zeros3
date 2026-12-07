package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type eofData273 struct{ r *bytes.Reader }

func (r eofData273) Read(p []byte) (int, error) {
	n, e := r.r.Read(p)
	if r.r.Len() == 0 && e == nil {
		e = io.EOF
	}
	return n, e
}
func TestMA273ExhaustedFirstChunkIngest(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, n := range []int{0, 4096, 16383, 33821, 65536, 131072, 262144, 700000} {
		r := rand.New(rand.NewPCG(uint64(n+9812), 3217))
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		hash := sha256.Sum256(b)
		for _, style := range []int{0, 1} {
			reader := func() io.Reader {
				q := bytes.NewReader(b)
				if style == 1 {
					return eofData273{q}
				}
				return q
			}
			count := 36
			if n > 1<<17 {
				count = 12
			}
			opt := ingestOptions{size: int64(n)}
			a, e := s.ingestStreamBase273(reader(), true, opt)
			z, f := s.ingestStream(reader(), true, opt)
			if e != nil || f != nil || a.objSHA256 != hash || z.objSHA256 != hash || !reflect.DeepEqual(a, z) {
				t.Fatal(n, style, e, f)
			}
			silly := ingestOptions{size: 1}
			w, g := s.ingestStream(reader(), false, silly)
			if g != nil || w.objSHA256 != hash || int64(n) != w.size || !reflect.DeepEqual(a.chunks, w.chunks) {
				t.Fatal("cannot trust size hint", n, style, g)
			}
			for rep := range 9 {
				for j := range 3 {
					mode := (rep + j) % 3
					read := s.ingestStreamBase273
					if mode == 1 {
						read = s.ingestStream
					}
					runtime.GC()
					var h0, h1 runtime.MemStats
					runtime.ReadMemStats(&h0)
					start := time.Now()
					for range count {
						w, g = read(reader(), true, opt)
						if g != nil || w.objSHA256 != hash {
							t.Fatal(n, style, mode, g)
						}
					}
					ns := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&h1)
					fmt.Printf("MA273 %d %d %d %d %d %d %d %d\n", n, style, len(a.chunks), rep, mode, count, h1.TotalAlloc-h0.TotalAlloc, ns)
				}
			}
		}
	}
}
