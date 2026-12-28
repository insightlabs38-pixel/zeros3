package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeALPHoldout3191(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var x struct {
		Sources []struct {
			File, SHA string
			Rows      int64
			Groups    []struct {
				Group   int
				Rows    int
				Columns []struct {
					Column int
					Pages  []struct {
						Offset, Payload, End int64
						Rows, Nonnull, Width int
						Mode                 string
						RawSHA               string `json:"raw_sha"`
						ValidSHA             string `json:"valid_sha"`
					}
				}
			}
		}
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3188/out/result.json")
	must(e)
	must(json.Unmarshal(p, &x))
	total := 0
	for _, s := range x.Sources {
		b, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-alp-holdout3188", s.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != s.SHA {
			t.Fatal("actual holdout source")
		}
		rd := bytes.NewReader(b)
		lim := repPQLimits{alpResearch: true}
		f, e := repPQOpen(rd, int64(len(b)), lim)
		must(e)
		if f.NumRows != s.Rows || len(f.RowGroups) != len(s.Groups) {
			t.Fatal("actual holdout footer")
		}
		pieces := map[repPQID][]byte{}
		start := time.Now()
		recipe, _, stats, e := repPQEncode(rd, int64(len(b)), repPQOptions{Limits: lim}, func(_ string, id repPQID, p []byte) error {
			if old, ok := pieces[id]; ok && !bytes.Equal(old, p) {
				return fmt.Errorf("member collision")
			}
			pieces[id] = bytes.Clone(p)
			return nil
		})
		must(e)
		enc := time.Since(start)
		get := func(id repPQID) ([]byte, error) {
			v, ok := pieces[id]
			if !ok {
				return nil, fmt.Errorf("missing member")
			}
			return v, nil
		}
		var out bytes.Buffer
		start = time.Now()
		must(repPQDecode(&out, recipe, get, lim))
		dec := time.Since(start)
		if !bytes.Equal(out.Bytes(), b) {
			t.Fatal("actual holdout whole replay")
		}
		actualALP := 0
		parsed, e := repPQparseRecipeMembersSelect(recipe, nil, false, lim, false, 0, 0)
		must(e)
		for _, seg := range parsed.Segs {
			if seg.Kind == repPQSegData && seg.Page != nil && seg.Page.Enc == 10 {
				actualALP++
			}
		}
		if recipe[0]&repPQrecipeALP == 0 || actualALP == 0 {
			t.Fatal("experimental ALP layout missing")
		}
		ranges, expectedALP := 0, 0
		for gi, g := range s.Groups {
			if f.RowGroups[gi].NumRows != int64(g.Rows) {
				t.Fatal("actual group row count")
			}
			for _, c := range g.Columns {
				var j int
				must(f.Pages(rd, &f.RowGroups[gi].Chunks[c.Column], func(pg *repPQPage, _ []byte) error {
					z := c.Pages[j]
					j++
					if pg.Off != z.Offset || pg.PayloadOff() != z.Payload || pg.End() != z.End || int(pg.NumValues) != z.Rows {
						return fmt.Errorf("actual page geometry")
					}
					if z.Mode == "alp" {
						if pg.Enc != 10 {
							return fmt.Errorf("ALP encoding")
						}
						expectedALP++
					}
					for _, off := range []int64{z.Payload, max(z.Payload, z.End-97)} {
						n := min(int64(97), z.End-off)
						var q bytes.Buffer
						_, e := repPQDecodeRange(&q, recipe, get, off, n, lim)
						if e != nil {
							return e
						}
						if !bytes.Equal(q.Bytes(), b[off:off+n]) {
							return fmt.Errorf("actual holdout selected bytes")
						}
						ranges++
					}
					return nil
				}))
				if j != len(c.Pages) {
					t.Fatal("actual page coverage")
				}
			}
		}
		if actualALP != expectedALP {
			t.Fatal("actual ALP logical coverage", actualALP, expectedALP)
		}
		var unique int
		for _, v := range pieces {
			unique += len(v)
		}
		t.Logf("actual %s bytes=%d version=%d recipe=%d members=%d total=%d logical=%d opaque=%d ALP logical=%d expected=%d selected=%d encode=%s decode=%s", s.File, len(b), recipe[0], len(recipe), unique, len(recipe)+unique, stats.LogicalChunks, stats.OpaqueChunks, actualALP, expectedALP, ranges, enc, dec)
		total += expectedALP
	}
	if total != 72 {
		t.Fatal("actual independent holdout ALP page coverage", total)
	}
}
