package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBacklogNSQuery1001(t *testing.T) {
	type event struct {
		gen  uint64
		page uint32
		hist bool
		n    uint32
		scan bool
	}
	var enabled, scanFlag atomic.Bool
	var mu sync.Mutex
	var trace []event
	nsPageTrace1001 = func(g uint64, p uint32, h bool, n uint32) {
		if enabled.Load() {
			mu.Lock()
			trace = append(trace, event{g, p, h, n, scanFlag.Load()})
			mu.Unlock()
		}
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1001_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 16384
	key := func(i int) string { return fmt.Sprintf("family/%04d/item/%06d", i/128, i) }
	for i := range keys {
		off := (i % 512) * 353
		b := raw[off : off+128]
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("fixture deep", e, vr.Issues)
	}
	file, e := os.Create(os.Getenv("ZEROS3_BACKLOG_1001_OUT"))
	if e != nil {
		t.Fatal(e)
	}
	defer file.Close()
	w := bufio.NewWriter(file)
	fmt.Fprintln(w, "pattern\tgen\tpage\thist\tbytes\tscan")
	r := rand.New(rand.NewSource(1001))
	scans := 0
	points := 0
	list := func(lo, hi int, prefix string, limit int) {
		scanFlag.Store(true)
		defer scanFlag.Store(false)
		start := ""
		next := lo
		for {
			pg, e := s.ListObjectsV2("b", prefix, "", start, limit)
			if e != nil {
				t.Fatal(e)
			}
			for _, q := range pg.contents {
				if next >= hi || q.key != key(next) || q.entry.size != 128 {
					t.Fatal("exact listing", next, q.key)
				}
				next++
			}
			if !pg.truncated {
				break
			}
			if pg.lastConsumedKey == start {
				t.Fatal("continuation")
			}
			start = pg.lastConsumedKey
		}
		if next != hi {
			t.Fatal("complete listing", next, hi)
		}
		scans++
	}
	point := func(i int) {
		q, e := s.lookupObject("b", key(i))
		if e != nil || q == nil || q.size != 128 {
			t.Fatal("exact point", i, e)
		}
		points++
	}
	for pattern := range 4 {
		mu.Lock()
		trace = nil
		mu.Unlock()
		scans = 0
		points = 0
		enabled.Store(true)
		switch pattern {
		case 0:
			for range 12 {
				list(0, keys, "", 256)
			}
		case 1:
			for range 4096 {
				point(r.Intn(keys))
			}
		case 2:
			for j := range 2048 {
				if j%128 == 0 {
					list(0, keys, "", 512)
				}
				if r.Intn(10) < 8 {
					point(r.Intn(1024))
				} else {
					point(r.Intn(keys))
				}
				if j%32 == 0 {
					k := r.Intn(8)
					list(k*128, (k+1)*128, fmt.Sprintf("family/%04d/", k), 32)
				}
			}
		case 3:
			for j := range 4096 {
				base := 0
				if j >= 2048 {
					base = keys / 2
				}
				if j%256 == 0 {
					k := base/128 + r.Intn(8)
					list(k*128, (k+1)*128, fmt.Sprintf("family/%04d/", k), 32)
				}
				if r.Intn(10) < 8 {
					point(base + r.Intn(1024))
				} else {
					point(r.Intn(keys))
				}
			}
		}
		enabled.Store(false)
		mu.Lock()
		for _, v := range trace {
			fmt.Fprintf(w, "%d\t%d\t%d\t%v\t%d\t%v\n", pattern, v.gen, v.page, v.hist, v.n, v.scan)
		}
		num := len(trace)
		mu.Unlock()
		t.Logf("nsquery1001 pattern=%d scans=%d points=%d native_page_requests=%d", pattern, scans, points, num)
	}
	if e = w.Flush(); e != nil {
		t.Fatal(e)
	}
	if e = file.Sync(); e != nil {
		t.Fatal(e)
	}
}
