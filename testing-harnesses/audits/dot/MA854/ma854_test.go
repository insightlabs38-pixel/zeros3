package main

import (
	"bytes"
	"testing"
)

func TestMA854OnlyShortNativeRangesGetAStreamHint(t *testing.T) {
	l := newAuthLab(t)
	for _, v := range ma851Cases(t) {
		l.put(v.name, v.data)
		root, _, e := l.s.repConstructAt(l.man(v.name), nil, nil, 0, true)
		mustOK(t, e)
		for _, n := range []int{1, 4096, 65536, repStreamPiece, min(len(v.data)-1, repStreamPiece+3), len(v.data)} {
			if n > len(v.data) {
				continue
			}
			lo := 0
			if n < len(v.data) {
				lo = (len(v.data) - n) / 2
			}
			rd, e := l.s.repOpenRootReader(root, byteRange{int64(lo), int64(lo + n - 1)})
			mustOK(t, e)
			if v.kind == repKindGit && n < len(v.data) {
				if rd != nil {
					rd.close()
					t.Fatal("Git should retain its existing unsupported-range fallback")
				}
				continue
			}
			p, ok := rd.(*primedReader)
			if !ok {
				if rd != nil {
					rd.close()
				}
				t.Fatalf("native reader not primed: %s/%d", v.name, n)
			}
			sr, ok := p.rd.(*repStreamReader)
			if !ok {
				rd.close()
				t.Fatal("native reader did not use the stream path")
			}
			want := int64(0)
			if n < len(v.data) && n < repStreamPiece {
				want = int64(n)
			}
			if sr.expected != want {
				rd.close()
				t.Fatalf("unexpected hint: %s/%d got=%d want=%d", v.name, n, sr.expected, want)
			}
			got := repCollectReader(t, rd)
			if !bytes.Equal(got, v.data[lo:lo+n]) {
				t.Fatal("exact bytes changed")
			}
		}
	}
}
