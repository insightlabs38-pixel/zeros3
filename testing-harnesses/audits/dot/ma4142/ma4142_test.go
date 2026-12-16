package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

var ma4142Mode int

func TestMA4142ParquetMetadataState(t *testing.T) {
	defer func() { ma4142Mode = 0 }()
	dir := os.Getenv("ZEROS3_MA4110_DIR")
	manifest, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	type fixture struct {
		File, Sha256 string
		Size         int
	}
	var r []fixture
	mustOK(t, json.Unmarshal(manifest, &r))
	for _, f := range r {
		if !strings.HasSuffix(f.File, ".parquet") || f.File == "pa_gzip.parquet" {
			continue
		}
		t.Run(f.File, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(dir, "data", f.File))
			mustOK(t, e)
			id := sha256.Sum256(raw)
			if len(raw) != f.Size || hex.EncodeToString(id[:]) != f.Sha256 {
				t.Fatal("changed holdout")
			}
			l := newAuthLab(t)
			l.put(f.File, raw)
			ma4142Mode = 0
			l.s.rep.hardCodecs.Store(true)
			mem := map[[32]byte][]byte{}
			root, _, e := l.s.repConstructMem(l.man(f.File), bytes.NewReader(raw), nil, 0, true, mem)
			l.s.rep.hardCodecs.Store(false)
			mustOK(t, e)
			if root == nil {
				t.Fatal("missing holdout replay")
			}
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			src.mem = mem
			env := &repEnv{Src: src, Limits: repProdLimits}
			call, e := env.open(root.Rep)
			mustOK(t, e)
			lim := repStructuredParquetLimits()
			wire, e := repSCparquetRecipe(call)
			mustOK(t, e)
			rec, e := repPQParseRecipe(wire, lim)
			mustOK(t, e)
			if len(rec.Segs) == 0 || len(rec.Cols) == 0 {
				t.Fatal("empty real query geometry")
			}
			last := rec.Segs[len(rec.Segs)-1]
			if (last.Kind != repPQSegFrame && last.Kind != repPQSegFrameComp) || last.Total <= 0 {
				t.Fatal("missing definite footer")
			}
			firstPage := -1
			for i, s := range rec.Segs {
				if s.Kind == repPQSegData && s.Total > 0 {
					firstPage = i
					break
				}
			}
			if firstPage < 0 {
				t.Fatal("missing typed page")
			}
			page := rec.Segs[firstPage]
			for _, schema := range []int{len(rec.Cols), 768} {
				rr := *rec
				rr.Cols = append([]repPQColRec(nil), rec.Cols...)
				for len(rr.Cols) < schema {
					rr.Cols = append(rr.Cols, rec.Cols[0])
				}
				for _, q := range []struct {
					scope string
					at, n int64
				}{{"footer", last.Off, min(last.Total, 512)}, {"page", page.Off, min(page.Total, 4096)}, {"whole", 0, rr.Size}} {
					rounds, repeats := 4, 4
					if q.scope == "footer" {
						repeats = 48
					}
					if q.scope == "whole" {
						repeats = 1
					}
					if testRace {
						rounds, repeats = 1, 1
					}
					var stock repPQRangeStats
					var used bool
					for trial := range rounds {
						for a := range 4 {
							m := (trial + a) % 4
							ma4142Mode = m
							var aa, bb runtime.MemStats
							runtime.ReadMemStats(&aa)
							now := time.Now()
							for range repeats {
								var out bytes.Buffer
								c, e := env.open(root.Rep)
								mustOK(t, e)
								st, e := repPQdecodeRange(&out, &rr, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, q.at, q.n, lim)
								mustOK(t, e)
								if !bytes.Equal(out.Bytes(), raw[q.at:q.at+q.n]) {
									t.Fatal("range changed", schema, q.scope, m)
								}
								if q.scope == "footer" && st.Pages != 0 {
									t.Fatal("footer unexpectedly touched a typed page")
								}
								if q.scope == "page" && st.Pages != 1 {
									t.Fatal("typed page scope changed")
								}
								if !used {
									stock, used = st, true
								} else if !reflect.DeepEqual(stock, st) {
									t.Fatal("component accounting changed", stock, st)
								}
							}
							ns := time.Since(now).Nanoseconds()
							runtime.ReadMemStats(&bb)
							t.Logf("MA4142 alloc fixture=%s cols=%d scope=%s arm=%d round=%d n=%d bytes=%d calls=%d ns=%d",
								f.File, schema, q.scope, m, trial, repeats, bb.TotalAlloc-aa.TotalAlloc, bb.Mallocs-aa.Mallocs, ns)
						}
					}
				}
			}
			t.Log("MA4142 exact: real parse and native byte replay, modeled wide unused-column state")
		})
	}
}
