//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

func ma45WindowLab(t testing.TB, zw2 bool) (*authLab, string, []byte) {
	t.Helper()
	defer func(a, b, c int64) { authWindowMin, authWindowSize, authSegmentSize = a, b, c }(authWindowMin, authWindowSize, authSegmentSize)
	authWindowMin, authWindowSize, authSegmentSize = 1<<20, 256<<10, 32<<10
	v0, v1 := df25Reloc(33, 3<<20)
	l := newAuthLab(t)
	l.put("base", v0)
	l.put("target", v1)
	p := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", MaxDepth: 2, MaxBases: 2, MinSaving: .05}, Profile: "archive"}
	p.noWindowCoding, p.noDemote, p.noLZRCFrames = zw2, zw2, true
	report := l.optimize(p)
	if report.Failed != 0 || report.Applied == 0 {
		t.Fatalf("window optimize: %+v", report)
	}
	for _, o := range []struct {
		k    string
		data []byte
	}{{"target", v1}, {"base", v0}} {
		sum := sha256.Sum256(o.data)
		rec, e := l.s.authLoad(sum)
		if e != nil {
			t.Fatal(e)
		}
		if rec == nil || rec.Form != authFormDelta {
			continue
		}
		c := l.s.newAuthCtx()
		x, _, e := c.body(sum, 0, 1)
		if e != nil {
			c.close()
			t.Fatal(e)
		}
		wb, ok := x.(*authWinBody)
		if !ok || !wb.wr.segmented || wb.wr.coded == zw2 {
			c.close()
			continue
		}
		t.Logf("MA45WINDOW zw2=%t key=%s frames=%d size=%d", zw2, o.k, wb.wr.Frames(), len(o.data))
		c.close()
		return l, o.k, o.data
	}
	t.Fatal("could not construct requested native windowed body")
	return nil, "", nil
}

func TestMA45NativeWindowSigned(t *testing.T) {
	g1CDCSpecific(t, "hook")
	for _, zw2 := range []bool{true, false} {
		t.Run(fmt.Sprintf("zw2=%t", zw2), func(t *testing.T) {
			l, k, plain := ma45WindowLab(t, zw2)
			l.offline(func() {})
			m := l.man(k)
			receipt := sha256.New()
			for _, rng := range []byteRange{
				{start: 0, end: 0}, {start: (32 << 10) - 15, end: (32 << 10) + 17}, {start: (256 << 10) - 258, end: (256 << 10) + 3834},
				{start: int64(len(plain) - 4096), end: int64(len(plain) - 1)},
				{start: 0, end: int64(len(plain) - 1)},
			} {
				f, e := l.s.authOpenReader(m, rng)
				if e != nil || f == nil {
					t.Fatalf("open %v %v", rng, e)
				}
				pr, ok := f.(*primedReader)
				if !ok {
					f.close()
					t.Fatalf("wrong reader %T", f)
				}
				rr, ok := pr.rd.(*authObjReader)
				if !ok {
					f.close()
					t.Fatalf("wrong native reader %T", pr.rd)
				}
				hashPresent := rr.h != nil
				wantHash := rr.whole || os.Getenv("MA45_WHOLE_HASH_ONLY") != "1"
				if hashPresent != wantHash {
					t.Fatalf("hash lifetime range=%v whole=%t has=%t expected=%t", rng, rr.whole, hashPresent, wantHash)
				}
				var got []byte
				for {
					v, e := f.next()
					if e == io.EOF {
						break
					}
					if e != nil {
						f.close()
						t.Fatal(e)
					}
					got = append(got, v...)
				}
				f.close()
				if !bytes.Equal(got, plain[rng.start:rng.end+1]) {
					t.Fatalf("wrong output at %v", rng)
				}
				receipt.Write(got)
				t.Logf("MA45HASH start=%d end=%d whole=%t allocated_hash=%t", rng.start, rng.end, rr.whole, hashPresent)
			}
			rep := df0SignedRun(t, l, df0Object{key: k, raw: plain}, df0Queries(len(plain), 24, 4508), 2, false)
			rep["uncoded_window"] = zw2
			rep["wire_receipt"] = fmt.Sprintf("%x", receipt.Sum(nil))
			df0Log(t, "MA45SIGNED", rep)
			l.verifyOK("signed window ranges")
		})
	}
}

func BenchmarkMA45DigestOpen(b *testing.B) {
	l, k, plain := ma45WindowLab(b, false)
	m := l.man(k)
	for _, w := range []int{1, 4096, len(plain)} {
		b.Run(fmt.Sprintf("%d", w), func(b *testing.B) {
			rng := byteRange{start: 0, end: int64(w - 1)}
			b.ReportAllocs()
			for b.Loop() {
				f, e := l.s.authOpenReader(m, rng)
				if e != nil || f == nil {
					b.Fatal(e)
				}
				got, e := f.next()
				f.close()
				if e != nil || len(got) != min(authReadPiece, w) || !bytes.Equal(got, plain[:len(got)]) {
					b.Fatal("primed read", e)
				}
			}
		})
	}
}
