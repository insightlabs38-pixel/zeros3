package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

var ma4288Mode atomic.Bool
var ma4288ViewCalls atomic.Int64

func TestMA4288OpaqueDirectView(t *testing.T) {
	defer ma4288Mode.Store(false)
	top := os.Getenv("ZEROS3_MA4288_ROOT")
	read := func(path string) []byte {
		b, e := os.ReadFile(filepath.Join(top, path))
		mustOK(t, e)
		return b
	}
	type pin struct {
		File, Sha256 string
		Size         int
	}
	var old []pin
	var medium, large pin
	mustOK(t, json.Unmarshal(read("ma4110/manifest.json"), &old))
	mustOK(t, json.Unmarshal(read("ma4288/fixture.json"), &medium))
	mustOK(t, json.Unmarshal(read("ma4270/fixture.json"), &large))
	medium.File, large.File = "duckdb-thin-list.parquet", "duckdb-mixed-list.parquet"
	var nested pin
	for _, f := range old {
		if f.File == "pa_nested.parquet" {
			nested = f
		}
	}
	for idx, f := range []pin{nested, medium, large} {
		t.Run(f.File, func(t *testing.T) {
			raw := read(filepath.Join([]string{"ma4110/data", "ma4288/data", "ma4270/data"}[idx], f.File))
			if len(raw) != f.Size || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.Sha256 {
				t.Fatal("fixture identity")
			}
			l := &repLab{t: t, dir: t.TempDir(), mode: repModePrefer, want: map[string][]byte{}}
			l.open()
			t.Cleanup(l.close)
			mustOK(t, l.s.CreateBucket("b"))
			l.put(f.File, raw)
			l.offline(func() {})
			l.s.SetAuthorityCache(0)
			l.s.SetWindowCache(0)
			ent, _ := l.manifest(f.File)
			root := repMustRoot(t, l.s, ent.manifestUUID)
			open := func() (*storeRepSource, *repCall) {
				s := l.s.newRepSource(root.Descs, nil)
				c, e := (&repEnv{Src: s, Limits: repProdLimits}).open(root.Rep)
				mustOK(t, e)
				return s, c
			}
			src, c := open()
			wire, e := repSCparquetRecipe(c)
			mustOK(t, e)
			rec, e := repPQParseRecipe(wire, repStructuredParquetLimits())
			mustOK(t, e)
			var page repPQSeg
			for _, s := range rec.Segs {
				if s.Kind == repPQSegOpaque && s.Total > page.Total {
					page = s
				}
			}
			if page.Page == nil {
				t.Fatal("missing opaque page")
			}
			p := int64(page.Page.Comp)
			id := rec.Digests[page.Member]
			direct := src.desc(id) == nil
			if direct != (idx < 2) || (idx == 1 && p < 64<<10) {
				t.Fatal("held fixture geometry differs", p, direct)
			}
			ma4288Mode.Store(true)
			start := ma4288ViewCalls.Load()
			pay, e := c.ma4288OpaqueView(id)
			mustOK(t, e)
			if d := ma4288ViewCalls.Load() - start; d != 0 && !direct || direct && d != 1 {
				t.Fatal("did not select correct trusted read route", d)
			}
			src.close()
			if sha256.Sum256(pay) != id || int64(len(pay)) != p {
				t.Fatal("verified bytes changed across cleanup")
			}
			off := page.Off + int64(len(page.Hdr))
			for _, q := range [][2]int64{{off - 1, 1}, {off + 1, min(4096, p-1)}, {off - 1, 2}, {page.Off, page.Total}} {
				var before any
				for v := range 2 {
					ma4288Mode.Store(v == 1)
					s, c := open()
					prior := ma4288ViewCalls.Load()
					var w bytes.Buffer
					n, e := repSCParquetRangeTo(c, &w, q[0], q[1])
					mustOK(t, e)
					if !bytes.Equal(w.Bytes(), raw[q[0]:q[0]+q[1]]) {
						t.Fatal("typed range changed", q)
					}
					hits := ma4288ViewCalls.Load() - prior
					if direct && v == 1 && hits != 1 || (!direct || v == 0) && hits != 0 {
						t.Fatal("wrong view hit count", hits, q)
					}
					stats := struct {
						Report repPQRangeStats
						Source any
					}{n, s.stats}
					if v == 0 {
						before = stats
					} else if !reflect.DeepEqual(before, stats) {
						t.Fatal("verified stored source operations changed", q, before, stats)
					}
					s.close()
				}
			}
			signed := gf2SignedReader(t, &authLab{t: t, dir: l.dir, s: l.s})
			n := int(min(4096, p-1))
			begin := int(off + 1)
			rounds, loops := 8, 8
			if testRace {
				rounds, loops = 1, 2
			}
			for r := range rounds {
				for a := range 2 {
					v := (a + r) & 1
					ma4288Mode.Store(v == 1)
					if !bytes.Equal(signed(f.File, begin, n), raw[begin:begin+n]) {
						t.Fatal("signed warm read drift")
					}
					hits, reads := ma4288ViewCalls.Load(), l.s.rep.rangeReads.Load()
					var b, m runtime.MemStats
					runtime.ReadMemStats(&b)
					now := time.Now()
					for range loops {
						if !bytes.Equal(signed(f.File, begin, n), raw[begin:begin+n]) {
							t.Fatal("signed replay drift")
						}
					}
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&m)
					h := ma4288ViewCalls.Load() - hits
					if l.s.rep.rangeReads.Load()-reads != int64(loops) || direct && v == 1 && h != int64(loops) || (!direct || v == 0) && h != 0 {
						t.Fatal("unexpected native route", v, h)
					}
					t.Logf("MA4288 signed fixture=%s direct=%t payload=%d round=%d arm=%d loops=%d borrows=%d ns=%d alloc=%d", f.File, direct, p, r, v, loops, h, ns, m.TotalAlloc-b.TotalAlloc)
				}
			}
			t.Logf("MA4288 exact fixture=%s direct=%t payload=%d", f.File, direct, p)
		})
	}
}
