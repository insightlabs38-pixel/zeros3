package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"testing"
	"time"
)

type row2057 struct {
	n int
	p *multipartPart
}

func page2057(s *Store, bucket, key, id string, marker, capn int, detached bool, after func()) (page listPartsPage, held time.Duration, err error) {
	s.mu.Lock()
	start := time.Now()
	up, err := s.lookupUploadLocked(bucket, key, id)
	if err != nil || capn <= 0 {
		held = time.Since(start)
		s.mu.Unlock()
		return
	}
	if !detached {
		nums := make([]int, 0, len(up.parts))
		for n := range up.parts {
			if n > marker {
				nums = append(nums, n)
			}
		}
		sort.Ints(nums)
		if len(nums) > capn {
			page.truncated = true
			nums = nums[:capn]
		}
		page.parts = make([]*multipartPart, len(nums))
		for i, n := range nums {
			page.parts[i] = up.parts[n]
		}
		if page.truncated {
			page.nextPartNumberMarker = nums[len(nums)-1]
		}
		held = time.Since(start)
		s.mu.Unlock()
		return
	}
	rows := make([]row2057, 0, len(up.parts))
	for n, p := range up.parts {
		if n > marker {
			rows = append(rows, row2057{n, p})
		}
	}
	held = time.Since(start)
	s.mu.Unlock()
	if after != nil {
		after()
	}
	slices.SortFunc(rows, func(a, b row2057) int {
		if a.n < b.n {
			return -1
		}
		if a.n > b.n {
			return 1
		}
		return 0
	})
	if len(rows) > capn {
		page.truncated = true
		rows = rows[:capn]
	}
	page.parts = make([]*multipartPart, len(rows))
	for i, x := range rows {
		page.parts[i] = x.p
	}
	if page.truncated {
		page.nextPartNumberMarker = rows[len(rows)-1].n
	}
	return
}
func TestBacklogDetachedMultipartParts2057(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("parts2057"))
	type fixture struct {
		key, id     string
		count, step int
	}
	fs := []fixture{{key: "dense", count: 4096, step: 1}, {key: "sparse", count: 1536, step: 6}}
	put := func(f fixture, n int, body []byte) {
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
		must(e)
		defer ing.budget.release()
		_, e = s.commitPart("parts2057", f.key, f.id, n, ing)
		must(e)
	}
	for i := range fs {
		f := &fs[i]
		f.id, e = s.CreateMultipartUpload("parts2057", f.key, "application/octet-stream", nil)
		must(e)
		for j := 1; j <= f.count; j++ {
			put(*f, j*f.step, []byte(fmt.Sprintf("original-part-%d", j%31)))
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal("original deep verify failed")
	}
	check := func(f fixture) {
		for _, q := range [][2]int{{0, 1}, {0, 1000}, {0, 10000}, {f.count * f.step / 2, 1000}, {f.count*f.step - 20, 1000}, {10000, 1000}, {0, 0}} {
			stock, e := s.ListPartsPage("parts2057", f.key, f.id, q[0], q[1])
			must(e)
			for _, arm := range []bool{false, true} {
				got, _, e := page2057(s, "parts2057", f.key, f.id, q[0], q[1], arm, nil)
				must(e)
				if !reflect.DeepEqual(stock, got) {
					t.Fatalf("page mismatch %s %v %v", f.key, q, arm)
				}
			}
		}
	}
	for _, f := range fs {
		check(f)
		for _, q := range [][2]int{{0, 1000}, {f.count * f.step / 2, 1000}, {f.count*f.step - 20, 1000}} {
			for pair := 0; pair < 6; pair++ {
				for order := 0; order < 2; order++ {
					arm := (pair+order)%2 == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					begin := time.Now()
					var lock time.Duration
					for j := 0; j < 64; j++ {
						_, h, e := page2057(s, "parts2057", f.key, f.id, q[0], q[1], arm, nil)
						must(e)
						lock += h
					}
					elapsed := time.Since(begin)
					runtime.ReadMemStats(&b)
					t.Logf("real %s marker=%d cap=%d pair=%d detached=%v wall=%d lock=%d alloc=%d mallocs=%d", f.key, q[0], q[1], pair, arm, elapsed.Nanoseconds(), lock.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		}
		prior, e := s.ListPartsPage("parts2057", f.key, f.id, 0, 1000)
		must(e)
		old := prior.parts[0]
		oldETag := old.etag
		got, _, e := page2057(s, "parts2057", f.key, f.id, 0, 1000, true, func() { put(f, f.step, []byte("different replacement bytes")) })
		must(e)
		if !reflect.DeepEqual(prior, got) || old.etag != oldETag {
			t.Fatal("detached snapshot changed")
		}
		now, e := s.ListPartsPage("parts2057", f.key, f.id, 0, 1000)
		must(e)
		if now.parts[0] == old || now.parts[0].etag == oldETag {
			t.Fatal("replacement missing")
		}
		check(f)
	}
	if _, _, e := page2057(s, "parts2057", "missing", "missing", 0, 0, true, nil); e == nil {
		t.Fatal("missing upload accepted")
	}
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal("replacement deep verify failed")
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	for _, f := range fs {
		check(f)
	}
	v, e = s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal("reopen deep verify failed")
	}
}
