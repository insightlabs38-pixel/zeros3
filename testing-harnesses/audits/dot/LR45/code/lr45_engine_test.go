package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

func TestLR45ActualStoreCASAliases(t *testing.T) {
	l := newAuthLab(t)
	base, target := lr45Input("amplified")
	l.put("base", base)
	man := l.man("base")
	if man.TotalLength != int64(len(base)) || len(man.Chunks) < 2 {
		t.Fatal("expected actual chunk-backed object")
	}
	rd := l.s.newAuthObjAt(man)
	defer rd.close()
	baseHash := sha256.Sum256(base)
	for _, pagesz := range []int{16 << 10, 64 << 10} {
		t.Run(fmt.Sprintf("page%d", pagesz), func(t *testing.T) {
			w := authWParams(1, man.TotalLength)
			w.PageSize = pagesz
			w.Coded, w.Resid, w.Demote = true, true, true
			idx, e := dwDcoreBuildWIndex(rd, man.TotalLength, w.Anchor, w.Workers, &baseHash)
			m73OK(t, e)
			var old [32]byte
			for _, on := range []bool{false, true} {
				m := &m73Meter{ReaderAt: rd}
				wrap := &lr45Provider{m73Meter: m, refs: man.Chunks, size: man.TotalLength}
				var r io.ReaderAt = m
				if on {
					r = wrap
				}
				var rec bytes.Buffer
				_, e = dwDcoreWEncode(&rec, bytes.NewReader(target), int64(len(target)), r, man.TotalLength, idx, w)
				m73OK(t, e)
				h := sha256.Sum256(rec.Bytes())
				if !on {
					old = h
				} else if h != old {
					t.Fatal("wrong record identity")
				}
				vr := l.s.newAuthObjAt(man)
				wr, e := dwDcoreOpenWRecord(bytes.NewReader(rec.Bytes()), int64(rec.Len()))
				m73OK(t, e)
				out := sha256.New()
				_, e = wr.Decode(out, vr, w)
				m73OK(t, e)
				targetHash := sha256.Sum256(target)
				if !bytes.Equal(out.Sum(nil), targetHash[:]) {
					t.Fatal("wrong target identity")
				}
				got, _, e := wr.DecodeRange(vr, w, (2<<20)-171, 401)
				m73OK(t, e)
				if !bytes.Equal(got, target[(2<<20)-171:(2<<20)+230]) {
					t.Fatal("wrong checked range")
				}
				vr.close()
				m73Log(t, map[string]any{"kind": "store-cas", "page_size": pagesz, "enabled": on, "record_sha": fmt.Sprintf("%x", h), "record_B": rec.Len(), "input_B": m.n.Load(), "input_calls": m.c.Load(), "man_chunks": len(man.Chunks), "alias_pages": wrap.covered, "alias_rows": wrap.nalias})
			}
		})
	}
}
