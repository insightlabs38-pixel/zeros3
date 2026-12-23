package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type auth232Case struct {
	name string
	blob []byte
}

func auth232CheckEnvelope(t *testing.T, blob []byte, bases []xdSrc, want []byte) {
	t.Helper()
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		t.Fatal(e, more)
	}
	var out []byte
	for i, f := range h.frames {
		lo := f.poff
		hi := lo + f.plen
		ops, e := xdDecodeFrame(&h, i, blob[lo:hi])
		if e != nil {
			t.Fatal(e)
		}
		for _, o := range ops {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			ref := h.bases[o.base]
			var b []byte
			for _, base := range bases {
				if base.sha == ref.SHA {
					b = base.data
					break
				}
			}
			if b == nil {
				t.Fatal("missing base")
			}
			q := b[o.off : o.off+o.n]
			if len(o.res) > 0 {
				for i, x := range q {
					out = append(out, x+o.res[i])
				}
			} else {
				out = append(out, q...)
			}
		}
	}
	if !bytes.Equal(out, want) || sha256.Sum256(out) != h.sha {
		t.Fatal("native envelope reconstruction")
	}
}

func TestBacklogAuth232PieceBoundaries(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_232_ROOT")
	a, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	src := []xdSrc{{sha: sha256.Sum256(a), data: a}}
	cases := []auth232Case{{"empty", nil}, {"raw-one", a[:1]}, {"raw-left", a[:xdPieceSize-1]}, {"raw-equal", a[:xdPieceSize]}, {"raw-right", a[:xdPieceSize+1]}, {"raw-source", a}, {"raw-gzip", gz[:16<<20]}}
	for _, span := range []int64{4 << 10, 64 << 10, 256 << 10} {
		blob, _, e := xdEncode(src, b, span)
		if e != nil {
			t.Fatal(e)
		}
		auth232CheckEnvelope(t, blob, src, b)
		cases = append(cases, auth232Case{fmt.Sprintf("delta-source-%d", span), blob})
	}
	for _, span := range []int64{4 << 10, 64 << 10} {
		data := gz[:8<<20]
		blob, _, e := xdEncodeOps(nil, []xdOp{{base: -1, lit: data, n: int64(len(data))}}, data, span)
		if e != nil {
			t.Fatal(e)
		}
		auth232CheckEnvelope(t, blob, nil, data)
		cases = append(cases, auth232Case{fmt.Sprintf("literal-gzip-%d", span), blob})
	}
	for _, v := range cases {
		t.Run(v.name, func(t *testing.T) {
			want := auth232StockEnds(v.blob)
			got := authPieceEnds(v.blob)
			if !reflect.DeepEqual(want, got) {
				t.Fatal("piece boundaries differ")
			}
			last := 0
			for _, end := range got {
				if end <= last || end-last > xdPieceSize || end > len(v.blob) {
					t.Fatal("piece bound")
				}
				last = end
			}
			if last != len(v.blob) {
				t.Fatal("coverage")
			}
			n := 2048
			if len(got) < 8 {
				n = 8192
			}
			for rep := 0; rep < 4; rep++ {
				for _, candidate := range []bool{rep%2 == 1, rep%2 == 0} {
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < n; i++ {
						var ends []int
						if candidate {
							ends = authPieceEnds(v.blob)
						} else {
							ends = auth232StockEnds(v.blob)
						}
						if len(ends) != len(want) {
							t.Fatal("length")
						}
						runtime.KeepAlive(ends)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&z)
					t.Logf("mode=%s bytes=%d pieces=%d rep=%d candidate=%t ops=%d wall=%s alloc=%d mallocs=%d", v.name, len(v.blob), len(want), rep, candidate, n, wall, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
				}
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ps, e := s.authWritePieces(t.Context(), v.blob)
			done()
			if e != nil || len(ps) != len(want) {
				t.Fatal(e, len(ps), len(want))
			}
			check := func() {
				off := 0
				for i, p := range ps {
					end := want[i]
					if p.Len != int64(end-off) || p.SHA != sha256.Sum256(v.blob[off:end]) {
						t.Fatal("piece identity")
					}
					b, e := s.casRead(p.SHA)
					if e != nil || !bytes.Equal(b, v.blob[off:end]) {
						t.Fatal(e)
					}
					off = end
				}
			}
			check()
			dir := s.root
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			check()
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if len(v.blob) > 0 {
				if _, e = s.authWritePieces(ctx, v.blob); e == nil {
					t.Fatal("canceled write")
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
		})
	}
}
func auth232StockEnds(blob []byte) []int {
	var units []int64
	if h, more, err := xdParseHeader(blob); err == nil && !more && h.total == int64(len(blob)) {
		units = append(units, h.hdrLen)
		for _, f := range h.frames {
			units = append(units, f.plen)
		}
	} else {
		units = []int64{int64(len(blob))}
	}
	var ends []int
	start, end := 0, 0
	for _, n := range units {
		if fill := int64(end - start); fill > 0 && (fill+n > xdPieceSize || fill >= authAlignFill) {
			ends, start = append(ends, end), end
		}
		for end += int(n); end-start >= xdPieceSize; start += xdPieceSize {
			ends = append(ends, start+xdPieceSize)
		}
	}
	if end > start {
		ends = append(ends, end)
	}
	return ends
}
