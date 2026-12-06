package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMA109NativeShape(t *testing.T) {
	for _, f := range ma100Files(t) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		data, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		d, e := repDXParse(bytes.NewReader(data), int64(len(data)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		d.Lim.MaxSlots = 4 << 20
		var code [256]int
		var annotation [32]int
		var widths [8]int
		run, runs, bigRuns, bigOps, maxRun := 0, 0, 0, 0, 0
		flush := func() {
			if run == 0 {
				return
			}
			runs++
			maxRun = max(maxRun, run)
			if run >= 8 {
				bigRuns++
				bigOps += run
			}
			run = 0
		}
		ma109Op = func(op uint32) {
			code[op]++
			if op >= 10 {
				run++
			} else {
				flush()
			}
		}
		ma109Value = func(k uint32, a int64) { annotation[k]++; widths[a]++ }
		w, e := repDXWalkAtVisit(d, bytes.NewReader(data), repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
		ma109Op, ma109Value = nil, nil
		flush()
		if e != nil {
			t.Fatal(e)
		}
		var n, s, anno int
		for i, x := range code {
			n += x
			if i >= 10 {
				s += x
			}
		}
		for _, x := range annotation {
			anno += x
		}
		t.Logf("profile109\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%v\t%v", filepath.Base(f), len(data), len(w.Items), n, s, runs, bigRuns, bigOps, maxRun, anno, annotation, widths)
	}
}
