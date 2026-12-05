package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"testing"
)

type ma47CancelWriter struct {
	out    bytes.Buffer
	cancel context.CancelFunc
}

func (w *ma47CancelWriter) Write(p []byte) (int, error) {
	n, e := w.out.Write(p)
	w.cancel()
	return n, e
}

type ma47ShortWriter struct{}

func (ma47ShortWriter) Write(p []byte) (int, error) { return max(0, len(p)-1), nil }

func ma47ProofLab(t testing.TB, n int) (*authLab, *authRecord, map[[32]byte]*authRecord, []byte) {
	t.Helper()
	l := newAuthLab(t)
	r := rand.New(rand.NewSource(int64(472801 + n)))
	base := make([]byte, n)
	r.Read(base)
	target := append([]byte(nil), base...)
	o := n / 3
	width := min(n-o-1, 27)
	r.Read(target[o : o+width])
	l.put("first", base)
	p, e := chunkPieces(l.man("first"))
	if e != nil {
		t.Fatal(e)
	}
	hash := sha256.Sum256(base)
	pin := &authRecord{SHA: hash, Size: int64(n), Gen: 1, Form: authFormPin, Pieces: p}
	ops := []xdOp{
		{n: int64(o), base: 0},
		{tpos: int64(o), n: int64(width), base: -1, lit: target[o : o+width]},
		{tpos: int64(o + width), n: int64(n - o - width), base: 0, off: int64(o + width)},
	}
	blob, dep, e := xdEncodeOps([]xdSrc{{sha: hash, data: base}}, ops, target, 64<<10)
	if e != nil || len(dep) != 1 {
		t.Fatalf("build candidate: %v, deps=%v", e, dep)
	}
	pcs, e := l.s.authWritePieces(context.Background(), blob)
	if e != nil {
		t.Fatal(e)
	}
	rec := &authRecord{SHA: sha256.Sum256(target), Size: int64(n), Gen: 1, Form: authFormDelta, Depth: 1, Bases: dep, Pieces: pcs}
	return l, rec, map[[32]byte]*authRecord{hash: pin}, target
}

func TestMA47ProofNative(t *testing.T) {
	g1CDCSpecific(t, "hook")
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprintf("grouped=%t", grouped), func(t *testing.T) {
			if grouped {
				b9Grouped(t, 8<<10)
			} else {
				authLegacyLayout(t)
			}
			for _, n := range []int{1301, 4096, 65837, 345987} {
				l, rec, pins, want := ma47ProofLab(t, n)
				l.offline(func() {})
				for _, rounds := range []int{0, 1, 7, 18} {
					var out bytes.Buffer
					full, probe, e := l.s.authProveWithOutput(context.Background(), rec, pins, rounds, &out)
					if e != nil || !bytes.Equal(out.Bytes(), want) || sha256.Sum256(out.Bytes()) != rec.SHA {
						t.Fatalf("proof n=%d probe=%d: %v", n, rounds, e)
					}
					t.Logf("MA47PROOF grouped=%t n=%d probes=%d fetched=%d probe_fetched=%.6f wire=%x", grouped, n, rounds, full, probe, sha256.Sum256(out.Bytes()))
				}
				if _, _, e := l.s.authProveWithOutput(context.Background(), rec, pins, 0, ma47ShortWriter{}); e != io.ErrShortWrite {
					t.Fatalf("bad writer result %v", e)
				}
				c, cancel := context.WithCancel(context.Background())
				cancel()
				if _, _, e := l.s.authProveWithOutput(c, rec, pins, 7, io.Discard); !errors.Is(e, context.Canceled) {
					t.Fatalf("cancellation %v", e)
				}
				if n > authReadPiece {
					mid, stop := context.WithCancel(context.Background())
					out := &ma47CancelWriter{cancel: stop}
					if _, _, e := l.s.authProveWithOutput(mid, rec, pins, 7, out); !errors.Is(e, context.Canceled) ||
						!bytes.Equal(out.out.Bytes(), want[:authReadPiece]) {
						t.Fatalf("mid-output cancellation: %v bytes=%d", e, out.out.Len())
					}
				}
			}
		})
	}
}

func TestMA47WriteNativePieces(t *testing.T) {
	g1CDCSpecific(t, "hook")
	old, coded := ma47Delta(t)
	l := newAuthLab(t)
	for _, f := range []ma47Data{{"legacy", old}, {"coded", coded}, {"opaque", coded[:len(coded)-1]}, {"empty", nil}} {
		got, e := l.s.authWritePieces(context.Background(), f.data)
		ends := authPieceEnds(f.data)
		if e != nil || len(got) != len(ends) {
			t.Fatalf("write %s: %v", f.name, e)
		}
		if len(ends) == 0 && got != nil {
			t.Fatal("empty write changed nil result")
		}
		at := 0
		h := sha256.New()
		for i, p := range got {
			want := f.data[at:ends[i]]
			if p.Len != int64(len(want)) || p.SHA != sha256.Sum256(want) {
				t.Fatal("piece identity", f.name, i)
			}
			d, e := l.s.casRead(p.SHA)
			if e != nil || !bytes.Equal(d, want) {
				t.Fatalf("published piece %s,%d: %v", f.name, i, e)
			}
			h.Write(d)
			at = ends[i]
		}
		t.Logf("MA47WRITE name=%s packets=%d sha=%x", f.name, len(got), h.Sum(nil))
		c, cancel := context.WithCancel(context.Background())
		cancel()
		if len(f.data) > 0 {
			if _, e := l.s.authWritePieces(c, f.data); !errors.Is(e, context.Canceled) {
				t.Fatalf("blocked write: %v", e)
			}
		}
	}
}

func BenchmarkMA47NativeProof(b *testing.B) {
	for _, n := range []int{1301, 4096, 65837} {
		l, rec, pins, _ := ma47ProofLab(b, n)
		for _, probes := range []int{0, 7, 18} {
			b.Run(fmt.Sprintf("%d/%d", n, probes), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_, _, e := l.s.authProveWithOutput(context.Background(), rec, pins, probes, io.Discard)
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
func BenchmarkMA47NativeWrite(b *testing.B) {
	old, coded := ma47Delta(b)
	l := newAuthLab(b)
	for _, f := range []ma47Data{{"legacy", old}, {"coded", coded}} {
		b.Run(f.name, func(b *testing.B) {
			if _, e := l.s.authWritePieces(context.Background(), f.data); e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, e := l.s.authWritePieces(context.Background(), f.data); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
