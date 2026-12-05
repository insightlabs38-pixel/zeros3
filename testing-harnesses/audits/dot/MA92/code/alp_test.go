package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"strings"
	"testing"
)

func TestMA92OfficialALPOpaque(t *testing.T) {
	b := ma92input(t, "alp_extended.zstd.parquet")
	want := [32]byte{0xb1, 0x4e, 0xbd, 0x02, 0xc6, 0x58, 0x4a, 0x45, 0x1a, 0x9d, 0x1c, 0xa2, 0xd0, 0x95, 0x04, 0x15, 0x62, 0x54, 0xa7, 0xfb, 0x73, 0x16, 0xd0, 0xab, 0xb0, 0xef, 0xce, 0x38, 0x59, 0x0b, 0xed, 0xb0}
	if sha256.Sum256(b) != want {
		t.Fatal("unexpected fixture digest")
	}
	for _, m := range []repPQCutMode{repPQCutContent, repPQCutFixed, repPQCutPage, repPQCutRecord} {
		r := bytes.NewReader(b)
		lim := (repPQLimits{Hard: true}).norm()
		f, e := repPQOpen(r, int64(len(b)), lim)
		if e != nil {
			t.Fatal(e)
		}
		a := repPQNewAnalyzer(r, f, lim)
		alp, actual := 0, 0
		for _, g := range f.RowGroups {
			for _, c := range g.Chunks {
				cc := c
				for _, e := range cc.Encodings {
					if e == 10 {
						alp++
						reason := a.ChunkSupport(&cc)
						if reason == "" || (reason != "encoding ENC10" && !strings.Contains(reason, "ALP")) {
							t.Fatalf("ALP is not classified opaque: %s", reason)
						}
						if err := f.Pages(r, &cc, func(p *repPQPage, _ []byte) error {
							if p.Enc == 10 {
								actual++
							}
							return nil
						}); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
		if alp == 0 || actual == 0 {
			t.Fatal(alp, actual)
		}
		wire, _, st, seen, order := ma92encode(t, b, repPQOptions{Cut: m, FixedCount: 257, Limits: lim})
		if int(st.OpaqueChunks) < alp {
			t.Fatal("ALP admitted as a logical stream", st)
		}
		get := func(id repPQID) ([]byte, error) {
			p, ok := seen[id]
			if !ok {
				return nil, io.ErrUnexpectedEOF
			}
			return p, nil
		}
		var out bytes.Buffer
		if e := repPQDecode(&out, wire, get, lim); e != nil || !bytes.Equal(out.Bytes(), b) {
			t.Fatal("official ALP whole", e)
		}
		for _, off := range []int{0, 3, 8407, len(b) / 4, len(b) / 2, len(b) - 4096, len(b) - 18} {
			n := min(4096, len(b)-off)
			out.Reset()
			if _, e := repPQDecodeRange(&out, wire, get, int64(off), int64(n), lim); e != nil || !bytes.Equal(out.Bytes(), b[off:off+n]) {
				t.Fatal("official ALP range", off, e)
			}
		}
		t.Logf("alp cut=%d metadata_chunks=%d data_pages=%d opaque=%d wire=%x order=%x", m, alp, actual, st.OpaqueChunks, sha256.Sum256(wire), order)
	}
}
