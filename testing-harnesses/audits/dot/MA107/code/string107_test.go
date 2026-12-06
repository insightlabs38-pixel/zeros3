package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA107StringRuns(t *testing.T) {
	b := make([]byte, 3*(64<<10)+512)
	h := sha256.New()
	scratch := make([]byte, 64<<10)
	r := &ma107ProbeReader{b: bytes.NewReader(b), trace: sha256.New()}
	n := 0
	for _, off := range []int64{2, 65531, 65534, 65535, 65536, 65538, 131068} {
		for _, body := range []int64{0, 1, 2, 4, 10, 63, 127, 128, 129, 4096, 65532} {
			for _, limit := range []int64{0, 1, 5, 64, body, body + 1, body + 2, 1 << 20} {
				for _, extent := range []int64{1, body + 1, body + 2} {
					for _, mode := range []int{0, 1, 2, 3} {
						b[off] = 42
						for i := int64(1); i <= body; i++ {
							b[off+i] = 0x61
						}
						b[off+body+1] = 0
						src := &repDXwalkSource{r: r, size: int64(len(b)), lo: -1, buf: scratch[:0]}
						r.count = 0
						r.trace.Reset()
						r.fault = mode == 3
						r.off = off + 1
						if mode == 1 {
							_ = src.span(off-1, 1)
						}
						if mode == 2 {
							src = repDXownedWalkSource(b)
						}
						f := &repDXFile{Size: int64(len(b)), Lim: repDXLimits{MaxStrLen: int(limit), MaxLEB: 5}}
						w := &repDXwalker{f: f, w: &repDXWalked{}, data: src, metadata: true}
						e := w.stringData(repDXSpan{Off: off, Len: extent, Count: 1})
						fmt.Fprintf(h, "%d/%d/%d/%d/%d/%v/%v/%v/%v/%d/%x\n", off, body, limit, extent, mode, e, src.err, w.w.StrOff, w.w.StrEnd, r.count, r.trace.Sum(nil))
						n++
					}
				}
			}
		}
	}
	t.Logf("string107 cases %d digest %x", n, h.Sum(nil))
}
