package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPuffinCountRange5052(t *testing.T) {
	ctx := context.Background()
	f, e := os.Open(os.Getenv("ZS_PUFFIN5052_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 65536), 1<<20)
	lim := PuffinDVLimits{MaxBlobBytes: 16 << 20, MaxFooterBytes: 4 << 20, MaxContainers: 100000, MaxPositions: 200000, MaxBlobs: 1000}
	n := 0
	total := 0
	for sc.Scan() {
		var x struct {
			Label, File string
			Off, Length int64
			Cardinality uint64
			Queries     [][3]uint64
		}
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_PUFFIN5045"), x.File))
		if e != nil {
			t.Fatal(e)
		}
		d, e := OpenPuffinDeletionVectorBlob(io.NewSectionReader(bytes.NewReader(b), x.Off, x.Length), x.Length, lim)
		if e != nil || d.Cardinality() != x.Cardinality {
			t.Fatal(x.Label, e)
		}
		start := time.Now()
		for _, q := range x.Queries {
			got, e := d.CountRange(ctx, q[0], q[1])
			if e != nil || got != q[2] {
				t.Fatal(x.Label, q, got, e)
			}
		}
		countTime := time.Since(start)
		// Independently compare the already qualified enumeration path, without
		// storing new row arrays, on a deterministic bounded sample.
		start = time.Now()
		for i, q := range x.Queries {
			if i%17 != 0 {
				continue
			}
			var count uint64
			e = d.VisitRange(ctx, q[0], q[1], x.Cardinality, func(uint64) error { count++; return nil })
			if e != nil || count != q[2] {
				t.Fatal("visit comparison", x.Label, q, count, e)
			}
		}
		t.Logf("label=%s queries=%d cardinality=%d count_ns=%d sampled_visit_ns=%d", x.Label, len(x.Queries), x.Cardinality, countTime.Nanoseconds(), time.Since(start).Nanoseconds())
		n++
		total += len(x.Queries)
		if _, e = d.CountRange(ctx, 4, 3); e == nil {
			t.Fatal("reversed")
		}
		if _, e = d.CountRange(ctx, 0, 1<<63+1); e == nil {
			t.Fatal("out of range")
		}
		c, cancel := context.WithCancel(ctx)
		cancel()
		if _, e = d.CountRange(c, 0, 1<<63); e == nil {
			t.Fatal("cancellation")
		}
	}
	if e = sc.Err(); e != nil || n != 17 || total != 5035 {
		t.Fatal(n, total, e)
	}
}
