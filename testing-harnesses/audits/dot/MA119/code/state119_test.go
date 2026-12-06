package main

import (
	"compress/gzip"
	"encoding/gob"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

func readSame119(t *testing.T, path string) trace119 {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	input := gob.NewDecoder(f)
	if strings.HasSuffix(path, ".gz") {
		zr, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer zr.Close()
		input = gob.NewDecoder(zr)
	}
	var x trace119
	if e = input.Decode(&x); e != nil {
		t.Fatal(e)
	}
	return x
}
func TestMA119FinalState(t *testing.T) {
	g := os.Getenv("MA119_TRACES")
	paths, e := filepath.Glob(g)
	if e != nil || len(paths) == 0 {
		t.Fatal(g, e)
	}
	total := 0
	for _, path := range paths {
		x := readSame119(t, path)
		ctx := &repCLCtx{str: x.Strings}
		f := &repCLFile{Excised: x.Headers}
		slots := x.Aliases
		full, err := repCLstrExtraBefore119(ctx, slots)
		if err != nil {
			t.Fatal(err)
		}
		// Extract source-table records from the physical order. Because both
		// reference sorts are stable, this is the same relative table order
		// that the append-only encoder sees before the only remaining sort.
		only := make([]repCLSlot, 0, x.TablePrefix)
		for _, z := range slots {
			if z.Table < repCLNumTables {
				only = append(only, z)
			}
		}
		if len(only) != x.TablePrefix || !sort.SliceIsSorted(only, func(i, j int) bool { return only[i].Off < only[j].Off }) {
			t.Fatal(x.File, "table geometry")
		}
		for _, in := range [][]repCLSlot{slots, only} {
			got, e := repCLstrExtra(ctx, in)
			if e != nil || !slices.Equal(full, got) || (full == nil) != (got == nil) {
				t.Fatal(x.File, "census", e)
			}
			for _, i := range []int{0, len(in) / 3, len(in) / 2, len(in) - 1} {
				q := append([]repCLSlot(nil), in...)
				q[i].Sp, q[i].Val = repCLSpStr, uint32(len(ctx.str)+1)
				a, b := repCLstrExtraBefore119(ctx, q)
				z, c := repCLstrExtra(ctx, q)
				if !slices.Equal(a, z) || err119(b) != err119(c) || (a == nil) != (z == nil) {
					t.Fatal(x.File, "first out-of-range", i)
				}
				total++
			}
			total++
		}
		if err119(repCLcheckSlotsBefore119(f, x.Validated)) != err119(repCLcheckSlots(f, x.Validated)) {
			t.Fatal(x.File, "slot validity")
		}
	}
	t.Logf("STATE119\t%d\t%d", len(paths), total)
}
