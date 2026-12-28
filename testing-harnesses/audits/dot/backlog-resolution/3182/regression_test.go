package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestBacklogNativeParquetALPRepresentation3182(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cases := []struct {
		path, sha string
		alp       bool
	}{{"/workspace/scratch/59970b1bf780/zs-alp3157/alp_extended.zstd.parquet", "b14ebd02c6584a451a9d1ca2d09504156254a7fb7316d0abb0efce38590bedb0", true}, {"/workspace/scratch/59970b1bf780/zs-geocomplex3141/complex.parquet", "271e9713c05eb7424dd90573bd13a5acd9b97dc95df402f95aae32f3b846ef71", false}}
	for _, x := range cases {
		b, e := os.ReadFile(x.path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.sha {
			t.Fatal("actual source")
		}
		pieces := map[repPQID][]byte{}
		lim := repPQLimits{alpResearch: true}
		start := time.Now()
		recipe, sz, stats, e := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: lim}, func(_ string, id repPQID, p []byte) error {
			if old, ok := pieces[id]; ok && !bytes.Equal(old, p) {
				return fmt.Errorf("component collision")
			}
			pieces[id] = bytes.Clone(p)
			return nil
		})
		must(e)
		enc := time.Since(start)
		get := func(id repPQID) ([]byte, error) {
			v, ok := pieces[id]
			if !ok {
				return nil, fmt.Errorf("missing component")
			}
			return v, nil
		}
		var out bytes.Buffer
		start = time.Now()
		must(repPQDecode(&out, recipe, get, lim))
		dec := time.Since(start)
		if !bytes.Equal(out.Bytes(), b) {
			t.Fatal("whole exact replay")
		}
		parsed, e := repPQparseRecipeMembersSelect(recipe, nil, false, lim, false, 0, 0)
		must(e)
		alp := 0
		for _, s := range parsed.Segs {
			if s.Kind == repPQSegData && s.Page != nil && s.Page.Enc == 10 {
				alp++
			}
		}
		if x.alp {
			if alp != 30 || recipe[0]&repPQrecipeALP == 0 {
				t.Fatal("actual logical ALP coverage", alp, recipe[0])
			}
			bad := bytes.Clone(recipe)
			bad[0] &^= repPQrecipeALP
			if _, e := repPQparseRecipeMembersSelect(bad, nil, false, lim, false, 0, 0); e == nil {
				t.Fatal("ALP missing version flag")
			}
		} else if alp != 0 || recipe[0]&repPQrecipeALP != 0 {
			t.Fatal("non-ALP recipe changed version", alp, recipe[0])
		}
		if x.alp {
			// Default encoder remains exactly opaque in this research-only candidate.
			stock, _, st, e := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{}, func(_ string, _ repPQID, _ []byte) error { return nil })
			must(e)
			if stock[0]&repPQrecipeALP != 0 || st.OpaqueChunks == 0 {
				t.Fatal("default admission changed")
			}
		}
		rd := bytes.NewReader(b)
		f, e := repPQOpen(rd, int64(len(b)), lim)
		must(e)
		ranges := 0
		for _, g := range f.RowGroups {
			for i := range g.Chunks {
				c := &g.Chunks[i]
				must(f.Pages(rd, c, func(p *repPQPage, _ []byte) error {
					off := p.PayloadOff()
					n := min(int64(97), p.End()-off)
					if n <= 0 {
						return nil
					}
					var q bytes.Buffer
					_, e := repPQDecodeRange(&q, recipe, get, off, n, lim)
					if e != nil {
						return e
					}
					if !bytes.Equal(q.Bytes(), b[off:off+n]) {
						return fmt.Errorf("selected exact original bytes")
					}
					ranges++
					return nil
				}))
			}
		}
		var unique int
		for _, v := range pieces {
			unique += len(v)
		}
		t.Logf("actual source=%s bytes=%d ver=%d recipe=%d unique=%d total=%d logical=%d opaque=%d ALP=%d ranges=%d enc=%s dec=%s sizes=%d", x.sha[:10], len(b), recipe[0], len(recipe), unique, len(recipe)+unique, stats.LogicalChunks, stats.OpaqueChunks, alp, ranges, enc, dec, sz.Total())
	}
}
