package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA3790LeafInflation(t *testing.T) {
	base := os.Getenv("MA3790_ASSETS")
	ids, e := os.ReadFile(filepath.Join(base, "ids"))
	mustOK(t, e)
	want := strings.Fields(string(ids))
	if len(want) < 10 {
		t.Fatal("fixture history is incomplete")
	}
	for _, name := range []string{"default", "full"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(base, name+".pack"))
			mustOK(t, e)
			t.Logf("MA3790 fixture name=%s pack=%d sha=%x ids=%d", name, len(data), sha256.Sum256(data), len(want))
			reps := 5
			if testRace {
				reps = 1
			}
			for i := 0; i < reps; i++ {
				var a, b, c runtime.MemStats
				runtime.ReadMemStats(&a)
				p0 := time.Now()
				p, e := repGTParsePackAt(bytes.NewReader(data), int64(len(data)), repGTSHA1, repGTLimits{})
				mustOK(t, e)
				parse := time.Since(p0).Nanoseconds()
				runtime.ReadMemStats(&b)
				p0 = time.Now()
				stats, e := p.Resolve()
				mustOK(t, e)
				resolve := time.Since(p0).Nanoseconds()
				runtime.ReadMemStats(&c)
				used := make([]bool, len(p.Entries))
				full, delta, ref, ofs := 0, 0, 0, 0
				for j, x := range p.Entries {
					if x.IsDelta() {
						delta++
						if x.Base < 0 || x.Base >= len(used) {
							t.Fatal("delta root unresolved")
						}
						used[x.Base] = true
						if x.Kind == repGTrefDelta {
							ref++
						} else {
							ofs++
						}
					} else {
						if x.Base >= 0 {
							t.Fatalf("full entry %d has base", j)
						}
						full++
					}
				}
				leaf := 0
				var leafPlain, fullPlain, leafCompressed int64
				got := make([]string, 0, len(p.Entries))
				for i, x := range p.Entries {
					got = append(got, hex.EncodeToString(x.ID))
					if !x.IsDelta() {
						fullPlain += x.Size
						if !used[i] {
							leaf++
							leafPlain += x.Size
							leafCompressed += x.ZEnd - x.ZOff
						}
					}
				}
				slices.Sort(got)
				if !slices.Equal(got, want) || full != stats.Full || delta != stats.Delta {
					t.Fatal("resolved object roster or counts differ from Git")
				}
				if name == "full" && (delta != 0 || leaf != full) {
					t.Fatal("full pack did not isolate uncompared roots")
				}
				if name == "default" && delta == 0 {
					t.Fatal("no authentic delta resolution in historical pack")
				}
				t.Logf("MA3790 price name=%s r=%d parseNs=%d parseBytes=%d resolveNs=%d resolveBytes=%d full=%d delta=%d ofs=%d ref=%d leaf=%d leafPlain=%d leafCompressed=%d plain=%d resolveInflated=%d", name, i, parse, b.TotalAlloc-a.TotalAlloc, resolve, c.TotalAlloc-b.TotalAlloc, full, delta, ofs, ref, leaf, leafPlain, leafCompressed, fullPlain, stats.Inflated)
			}
			t.Log("MA3790 exact: resolved IDs and object counts match the independent native Git roster")
		})
	}
}
