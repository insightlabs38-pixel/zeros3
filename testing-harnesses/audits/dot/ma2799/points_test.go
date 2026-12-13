package main

import (
	"os"
	"runtime"
	"testing"
)

var ma2799RowSink locRec

func TestMA2799Rows(t *testing.T) {
	dir := os.Getenv("MA2768_FIXTURE")
	if dir == "" {
		t.Skip("read-only native locator fixture only")
	}
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	var found *locRun
	for _, ix := range s.packSnap().levels {
		if ix.run != nil && ix.run.run.rows != nil {
			found = ix.run.run
			break
		}
	}
	if found == nil {
		t.Fatal("need actual native mapped rows")
	}
	// A read-only descriptor with the same metadata and fd exercises
	// the ordinary file branch without changing the original mapping.
	disk := *found
	disk.rows = nil
	points := make([]uint32, 1024)
	for i := range points {
		points[i] = uint32((i*251 + 13) % found.count)
	}
	var want [1024]locRec
	for i, k := range points {
		mustOK(t, disk.readRow(k, &want[i]))
	}
	var row locRec
	for i, k := range points {
		mustOK(t, found.readRow(k, &row))
		if row != want[i] {
			t.Fatal("mapped vs file mismatch", i)
		}
	}
	n := testing.AllocsPerRun(32, func() {
		for _, k := range points {
			if e := found.readRow(k, &row); e != nil {
				panic(e)
			}
			ma2799RowSink = row
		}
	})
	runtime.KeepAlive(found)
	t.Logf("MA2799 physical mapped mode=%s rows=%d allocations=%.0f", os.Getenv("MA2799_SCRATCH"), len(points), n)
}
