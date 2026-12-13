package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func ma2843Run(d *packDigestSet, rows []packEntry) error {
	d.reset(uint64(len(rows)))
	for i := range rows {
		d.add(&rows[i].sha)
	}
	return d.check(len(rows), func(i int) *[32]byte { return &rows[i].sha })
}

func TestMA2843RegularDuplicate(t *testing.T) {
	for _, count := range []int{2, 18, 129, 513} {
		r := make([]packEntry, count)
		for i := range r {
			r[i].sha = sha256.Sum256([]byte(fmt.Sprint("ordinary-record-", i)))
		}
		r[count-1].sha = r[0].sha // valid digest duplicated in a table; do not write a file.
		var d packDigestSet
		want := fmt.Sprintf("pack: index entry %d repeats chunk %x", count-1, r[0].sha)
		if err := ma2843Run(&d, r); err == nil || err.Error() != want {
			t.Fatalf("want %q, got %v", want, err)
		}
		r[count-1].sha = sha256.Sum256([]byte("distinct last record"))
		if err := ma2843Run(&d, r); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMA2843DigestCosts(t *testing.T) {
	input := os.Getenv("MA2843_INPUT")
	shape := os.Getenv("MA2843_SHAPE")
	if input == "" {
		t.Skip("native digest repeat check fixture")
	}
	b, e := os.ReadFile(input)
	mustOK(t, e)
	full, id, e := readPackLayout(bytes.NewReader(b), int64(len(b)))
	mustOK(t, e)
	if len(full) < 200000 || sha256.Sum256(b[:len(b)-64]) != id {
		t.Fatal("large valid pack fixture required")
	}
	var d packDigestSet
	switch shape {
	case "wide-tiny", "wide-mid", "large":
		mustOK(t, ma2843Run(&d, full))
	case "fresh-tiny":
	default:
		t.Fatal(shape)
	}
	reps, n := 1024, 96
	switch shape {
	case "wide-mid":
		reps, n = 180, 4096
	case "large":
		reps, n = 8, len(full)
	}
	runtime.GC()
	var a, z runtime.MemStats
	runtime.ReadMemStats(&a)
	c, w0 := df72CPU(), time.Now()
	hits := 0
	for j := 0; j < reps; j++ {
		i := 0
		if n != len(full) {
			i = (j * 211) % (len(full) - n)
		}
		if e := ma2843Run(&d, full[i:i+n]); e != nil {
			t.Fatal(e)
		}
		hits += d.hits
	}
	cpu, wall := df72CPU()-c, time.Since(w0)
	runtime.ReadMemStats(&z)
	t.Logf("MA2843 shape=%s arm=%s pair=%s rows=%d rep=%d hits=%d input=%x cpu=%d wall=%d alloc=%d", shape, os.Getenv("MA2843_MODE"), os.Getenv("MA2843_PAIR"), n, reps, hits, id, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
}
