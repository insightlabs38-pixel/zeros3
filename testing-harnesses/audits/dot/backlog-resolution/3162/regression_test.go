package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestBacklogNativeParquetALPGolden3162(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	b, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-alp3157/alp_extended.zstd.parquet")
	must(e)
	if sha(b) != "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0" {
		t.Fatal("actual source")
	}
	x, e := os.ReadFile("/tmp/zs-resume/studies/3159/out/result.json")
	must(e)
	var cases []struct {
		Group, Column, Width, Nonnull int
		WireSHA                       string `json:"wire_sha"`
		DecodedSHA                    string `json:"decoded_sha"`
		Vectors                       []string
	}
	must(json.Unmarshal(x, &cases))
	rd := bytes.NewReader(b)
	f, e := repPQOpen(rd, int64(len(b)), repPQLimits{})
	must(e)
	pages, vectors, values := 0, 0, 0
	for _, r := range cases {
		rg := f.RowGroups[r.Group]
		c := &rg.Chunks[r.Column]
		col := f.Columns[r.Column]
		if col.MaxDef != 1 || col.MaxRep != 0 || c.Codec != 0 || col.Phys != map[int]int{4: 4, 8: 5}[r.Width] {
			t.Fatal("actual column", r.Group, r.Column, col)
		}
		must(f.Pages(rd, c, func(p *repPQPage, h []byte) error {
			if p.Type != 0 || p.Enc != 10 || p.DefEnc != 3 || p.Comp != p.Uncomp || int64(p.NumValues) != rg.NumRows {
				return fmt.Errorf("actual page")
			}
			body, e := repPQReadPayload(rd, p)
			if e != nil {
				return e
			}
			lv, v, e := repPQsplitV1(repPQcolSpec{Phys: col.Phys, MaxDef: col.MaxDef}, body)
			if e != nil {
				return e
			}
			if len(lv) < 4 || int(binary.LittleEndian.Uint32(lv)) != len(lv)-4 {
				return fmt.Errorf("level extent")
			}
			defs, _, _, used, e := repPQhybridDecode(lv[4:], 1, int(p.NumValues))
			if e != nil {
				return e
			}
			if used != len(lv)-4 {
				return fmt.Errorf("level consumption")
			}
			nn := 0
			for _, d := range defs {
				if d > 1 {
					return fmt.Errorf("level")
				}
				nn += int(d)
			}
			if nn != r.Nonnull || sha(v) != r.WireSHA {
				return fmt.Errorf("actual value extent")
			}
			a, e := openALP(v, r.Width, nn, repPQMaxPageValues)
			if e != nil {
				return e
			}
			all, e := a.all(nn * r.Width)
			if e != nil {
				return e
			}
			if sha(all) != r.DecodedSHA || len(a.offs) != len(r.Vectors) {
				return fmt.Errorf("actual decode")
			}
			for i, w := range r.Vectors {
				z, e := a.vector(i, a.vs*a.width)
				if e != nil {
					return e
				}
				if sha(z) != w {
					return fmt.Errorf("selected vector %d", i)
				}
				vectors++
			}
			pages++
			values += nn
			return nil
		}))
		if got := repPQNewAnalyzer(rd, f, repPQLimits{}).ChunkSupport(c); got == "" {
			t.Fatal("default must not claim exact ALP encoder")
		}
	}
	if pages != 30 || vectors != 596 || values != 54144 {
		t.Fatal("conformance coverage", pages, vectors, values)
	}
	t.Logf("actual native container ALP pages=%d vectors=%d nonnull=%d exact original bits; opaque default unchanged", pages, vectors, values)
}
