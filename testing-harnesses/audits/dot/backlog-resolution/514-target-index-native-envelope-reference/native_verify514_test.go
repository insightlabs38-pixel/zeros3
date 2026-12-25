package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func check514(t *testing.T, blob, a, b []byte) (dictBytes, frames, dictFrames int) {
	h, more, e := xdParseHeader(blob)
	if e != nil || more || h.total != int64(len(blob)) {
		t.Fatal("native header", e)
	}
	if h.sha != sha256.Sum256(b) || h.size != int64(len(b)) {
		t.Fatal("native identity")
	}
	for i, f := range h.frames {
		p := blob[f.poff : f.poff+f.plen]
		frames++
		if f.mode&xdModeDict != 0 {
			segs, _, e := xdParseDictDesc(&h, p)
			if e != nil {
				t.Fatal(e)
			}
			dictFrames++
			for _, q := range segs {
				dictBytes += int(q.n)
			}
		}
		dict := func(segs []xdDictSeg) ([]byte, error) {
			var d []byte
			for _, q := range segs {
				if q.base != 0 || q.off < 0 || q.n <= 0 || q.off+q.n > int64(len(a)) {
					return nil, fmt.Errorf("dict geometry")
				}
				d = append(d, a[q.off:q.off+q.n]...)
			}
			return d, nil
		}
		prog, e := xdLowerFrame(&h, i, p, dict)
		if e != nil {
			t.Fatal("native lower", e)
		}
		var out []byte
		for _, o := range prog.ops(nil, prog.tpos, prog.tpos+prog.span, len(prog.rel)) {
			if o.base < 0 {
				out = append(out, o.lit...)
				continue
			}
			if o.base != 0 || o.off < 0 || o.off+o.n > int64(len(a)) {
				t.Fatal("base geometry")
			}
			q := a[o.off : o.off+o.n]
			if o.res != nil {
				for j, v := range q {
					out = append(out, v+o.res[j])
				}
			} else {
				out = append(out, q...)
			}
		}
		if !bytes.Equal(out, b[f.tpos:f.tpos+f.span]) {
			t.Fatal("exact native frame", i)
		}
	}
	return
}
