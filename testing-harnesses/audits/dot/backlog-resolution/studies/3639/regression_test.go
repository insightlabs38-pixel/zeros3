package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeParquetColdAdmission3639(t *testing.T) {
	type row struct {
		Name, Path, SHA                         string
		Cols, Rows, Rowgroups, Footer, Physical int
	}
	var rows []row
	for _, file := range []string{"/tmp/zs-resume/studies/3639/out/producers.json", "/tmp/zs-resume/studies/3640/out/medium.json"} {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		var add []row
		if e = json.Unmarshal(b, &add); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, add...)
	}
	if len(rows) != 7 {
		t.Fatal("actual producer inventory")
	}
	passed := 0
	for _, p := range rows {
		t.Run(p.Name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			raw, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.SHA {
				t.Fatal("pinned source")
			}
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			builder := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer builder.close()
			rep, e := builder.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
			if e != nil {
				t.Logf("actual native structured admission refused columns=%d rowgroups=%d footer=%d: %v", p.Cols, p.Rowgroups, p.Footer, e)
				return
			}
			id, e := builder.finishRep(rep)
			must(e)
			must(builder.flush())
			must(builder.proof(id, int64(len(raw)), sha256.Sum256(raw)))
			call, e := builder.env.open(id)
			must(e)
			full, e := repSCparquetParse(call, false, 0, 0)
			must(e)
			cost := full.retained(len(call.Rep.Recipe))
			st := time.Now()
			floor, ok := parquetRetainedFloor3639(call.Rep.Recipe, len(call.Rep.Members))
			floorWall := time.Since(st)
			if !ok || floor > cost {
				t.Fatal("exact cold admission floor cannot exceed full retained", floor, cost)
			}
			t.Logf("actual preparse floor=%d actual retained=%d floor parse=%s", floor, cost, floorWall)
			t.Logf("actual native recipe=%d members=%d cols=%d segments=%d full retained=%d default admission limit=%d", len(call.Rep.Recipe), len(call.Rep.Members), len(full.Cols), len(full.Segs), cost, repReadCacheBytes/4)
			for _, cap := range []int64{4 << 20, 24 << 20, repReadCacheBytes} {
				cache := newRepReadCache(cap)
				cache.putDerived(id, full, cost)
				admitted := cache.getDerived(id) != nil
				if admitted != (cost <= cap/4) {
					t.Fatal("actual native cache admission accounting")
				}
				if floor > cap/4 && admitted {
					t.Fatal("false non-admission floor")
				}
				t.Logf("actual byte budget=%d derived admitted=%v floor proves refusal=%v", cap, admitted, floor > cap/4)
			}
			type metrics struct {
				wall       time.Duration
				allocation uint64
				retained   int64
			}
			for _, off := range []int64{int64(len(raw) / 2), int64(len(raw) - 4096)} {
				n := int64(4096)
				var fulls, scopeds []metrics
				for round := 0; round < 3; round++ {
					for _, scoped := range []bool{round%2 != 0, round%2 == 0} {
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						parsed, e := repSCparquetParse(call, scoped, off, off+n)
						duration := time.Since(start)
						runtime.ReadMemStats(&z)
						must(e)
						var out bytes.Buffer
						_, e = repPQdecodeRange(&out, parsed, call.structuredGet, off, n, repStructuredParquetLimits())
						must(e)
						if !bytes.Equal(out.Bytes(), raw[off:off+n]) {
							t.Fatal("actual exact parsed range")
						}
						m := metrics{duration, z.TotalAlloc - a.TotalAlloc, parsed.retained(len(call.Rep.Recipe))}
						if scoped {
							scopeds = append(scopeds, m)
						} else {
							fulls = append(fulls, m)
						}
						t.Logf("actual range=%d scoped=%v parse=%s alloc=%d retained=%d", off, scoped, m.wall, m.allocation, m.retained)
					}
				}
				for _, cached := range []bool{false, true} {
					if cached {
						call.env.Cache = newRepReadCache(repReadCacheBytes)
					} else {
						call.env.Cache = nil
					}
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var out bytes.Buffer
					_, e = repSCParquetRangeTo(call, &out, off, n)
					duration := time.Since(start)
					runtime.ReadMemStats(&z)
					must(e)
					if !bytes.Equal(out.Bytes(), raw[off:off+n]) {
						t.Fatal("native cold selected range")
					}
					t.Logf("actual cold native default cache=%v range=%d wall=%s allocation=%d", cached, off, duration, z.TotalAlloc-a.TotalAlloc)
				}
				call.env.Cache = nil
			}
			passed++
		})
	}
	if passed == 0 {
		t.Fatal("no actual native structured profile")
	}
}
