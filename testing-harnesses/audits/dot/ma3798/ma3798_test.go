package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

var ma3798Delayed, ma3798Count bool
var ma3798Candidate, ma3798Probes, ma3798Exceptions int64

func TestMA3798Restore(t *testing.T) {
	defer func() { ma3798Delayed = false; ma3798Count = false }()
	compiler, e := os.ReadFile(filepath.Join(runtime.GOROOT(), "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH, "compile"))
	mustOK(t, e)
	pe := b9GoBinaries(t)["windows"][0]
	for _, a := range []struct {
		name string
		data []byte
	}{{"compiler", compiler}, {"windows", pe}} {
		t.Run(a.name, func(t *testing.T) {
			im, e := exeParse(a.data)
			mustOK(t, e)
			canonical := bytes.Clone(a.data)
			tb, e := exeNormalize(canonical, im)
			mustOK(t, e)
			// Load the published serialized map, not normalization-time aliases.
			unit := exeUnitTable(im.units)
			tb, e = exeParseTables(tb.marshal(), int64(len(a.data)))
			mustOK(t, e)
			tb.hashes, tb.units, e = exeParseUnits(unit)
			mustOK(t, e)
			code := -1
			for i, r := range tb.regions {
				if r.code && (code < 0 || r.size > tb.regions[code].size) {
					code = i
				}
			}
			if code < 0 {
				t.Fatal("real fixture had no code region")
			}
			r := tb.regions[code]
			if r.size < 128<<10 {
				t.Fatal("code region too small for the holdout")
			}
			input := bytes.NewReader(canonical)
			for _, shape := range []string{"sparse", "whole-region"} {
				var spans [][2]int64
				if shape == "sparse" {
					for i := 0; i < 24; i++ {
						x := (int64(i) * 734023) % (r.size - 4096)
						spans = append(spans, [2]int64{x, x + 4096})
					}
				} else {
					spans = [][2]int64{{0, r.size}}
				}
				check := func() {
					for _, span := range spans {
						var out bytes.Buffer
						mustOK(t, tb.readRegion(code, input, span[0], span[1], &out))
						if !bytes.Equal(out.Bytes(), a.data[r.off+span[0]:r.off+span[1]]) {
							t.Fatal("normalized code restore changed bytes")
						}
					}
				}
				for _, delayed := range []bool{false, true} {
					ma3798Delayed, ma3798Count = delayed, true
					ma3798Candidate, ma3798Probes, ma3798Exceptions = 0, 0, 0
					check()
					if ma3798Probes == 0 || ma3798Probes > ma3798Candidate || !delayed && ma3798Probes != ma3798Candidate {
						t.Fatal("exception attribution not exercised")
					}
					t.Logf("MA3798 work name=%s shape=%s delayed=%t candidates=%d map=%d protected=%d", a.name, shape, delayed, ma3798Candidate, ma3798Probes, ma3798Exceptions)
				}
				ma3798Count = false
				rounds := 5
				if testRace {
					rounds = 1
				}
				for j := 0; j < rounds; j++ {
					arms := []int{0, 1, 2}
					if j%2 == 1 {
						arms = []int{2, 1, 0}
					}
					for _, i := range arms {
						ma3798Delayed = i == 1
						var x, y runtime.MemStats
						runtime.ReadMemStats(&x)
						start := time.Now()
						check()
						ns := time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&y)
						t.Logf("MA3798 price name=%s shape=%s r=%d arm=%d ns=%d alloc=%d", a.name, shape, j, i, ns, y.TotalAlloc-x.TotalAlloc)
					}
				}
			}
			t.Logf("MA3798 exact: %s code bytes; %s exceptions recorded", a.name, fmt.Sprint(len(tb.except)))
		})
	}
}
