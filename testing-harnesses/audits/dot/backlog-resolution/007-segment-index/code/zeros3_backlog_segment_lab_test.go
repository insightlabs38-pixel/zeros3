//go:build backloglab

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

const backlogSealObjects = 3000

func backlogSealBody(i int) []byte {
	data := make([]byte, 128)
	binary.LittleEndian.PutUint64(data, uint64(i))
	for j := 8; j < len(data); j++ {
		data[j] = byte(i*31 + j*73)
	}
	return data
}

func TestBacklogSealMeasure(t *testing.T) {
	if dir := os.Getenv("ZEROS3_BACKLOG_SEG_BUILD"); dir != "" {
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < backlogSealObjects; i++ {
			_, e = backlogLabPut(s, "b", fmt.Sprintf("obj-%05d", i), backlogSealBody(i), "application/octet-stream")
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		return
	}
	dir := os.Getenv("ZEROS3_BACKLOG_SEG_STORE")
	if dir == "" {
		t.Skip("owned disposable fixture required")
	}
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var n int
	var size int64
	_, e = s.segs.rotate(func(_ uint64, entries []packEntry, sz int64) bool { n, size = len(entries), sz; return false })
	if e != nil || n <= 1024 || size >= segMinSealBytes {
		t.Fatalf("fixture %d records %d bytes: %v", n, size, e)
	}
	if os.Getenv("ZEROS3_BACKLOG_SEG_CUT") == "1" {
		// Process-cut test on an owned disposable fixture: after a partial
		// second index write, exit before footer publication and sync.
		old, calls := segWriteAt, 0
		segWriteAt = func(f *os.File, body []byte, off int64) (int, error) {
			if off >= size {
				calls++
				if calls == 2 {
					if _, err := f.WriteAt(body[:len(body)/2], off); err != nil {
						os.Exit(78)
					}
					os.Exit(77)
				}
			}
			return old(f, body, off)
		}
		s.sealSegments()
		t.Fatal("requested index cut was not reached")
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	s.sealSegments()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)
	ids := []string{}
	for _, p := range s.packSnap().packs {
		if !p.open {
			ids = append(ids, p.id)
		}
	}
	if len(ids) != 1 {
		t.Fatalf("expected one exact sealed pack: %v", ids)
	}
	t.Logf("records=%d segment=%d seal=%s allocated=%d mallocs=%d pack=%s", n, size, elapsed, after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, ids[0])
	for i := 0; i < backlogSealObjects; i++ {
		_, data, e := backlogLabGet(s, "b", fmt.Sprintf("obj-%05d", i))
		if e != nil || !bytes.Equal(data, backlogSealBody(i)) {
			t.Fatalf("body %d: %v", i, e)
		}
	}
	if res, e := s.Verify(true); e != nil || !res.OK() {
		t.Fatalf("deep verify: %v", e)
	}
}
