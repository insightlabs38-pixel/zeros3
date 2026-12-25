package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

type list255Builder func(*listRef, []byte, listGetter) (listRef, []segRecord, error)

func TestBacklogList255Construction(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, v := range []struct {
		path string
		size int
	}{
		{"ingest84/corpus/real-cldr-crd-concat", 32 << 20},
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 128 << 20},
	} {
		t.Run(filepath.Base(v.path), func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, v.path))
			if e != nil {
				t.Fatal(e)
			}
			body := make([]byte, v.size)
			for off := 0; off < len(body); {
				off += copy(body[off:], src)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if _, e = s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body)); e != nil {
				t.Fatal(e)
			}
			_, sm, e := s.headServed("b", "log")
			if e != nil || sm.list == nil {
				t.Fatal("actual paged root", e)
			}
			raw, e := listRows(sm.list, s.listNodeStored(nil))
			if e != nil {
				t.Fatal(e)
			}
			ref, nodes, e := listAppend(nil, raw, nil)
			if e != nil || ref != *sm.list {
				t.Fatal("actual native initial root", e)
			}
			var wg sync.WaitGroup
			for worker := 0; worker < 4; worker++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					get := s.listNodeStored(nil)
					add := raw[:min(len(raw), (worker+1)*manifestBinChunk)]
					a, an, e := listAppend255Stock(sm.list, add, get)
					if e != nil {
						t.Error(e)
						return
					}
					b, bn, e := listAppend(sm.list, add, get)
					if e != nil || a != b || !reflect.DeepEqual(an, bn) {
						t.Errorf("concurrent builder mismatch %v", e)
					}
				}()
			}
			wg.Wait()
			for i := 0; i < 8; i++ {
				add := src[i*2048 : (i+1)*2048]
				if _, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(len(body)), size: int64(len(add))}, bytes.NewReader(add)); e != nil {
					t.Fatal(e)
				}
				body = append(body, add...)
			}
			_, current, e := s.headServed("b", "log")
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			wantBody := sha256.Sum256(body)
			if e = s.eachServed(current, 0, int64(len(body)), func(b []byte) { h.Write(b) }); e != nil || !bytes.Equal(h.Sum(nil), wantBody[:]) {
				t.Fatal("native whole", e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
			t.Logf("family=%s actual_rows=%d actual_nodes=%d", filepath.Base(v.path), len(raw)/manifestBinChunk, len(nodes))
			builders := []list255Builder{listAppend255Stock, listAppend}
			counts := []int{1, 8, 16, 64, len(raw) / manifestBinChunk, 4096, 65536, 262144}
			if os.Getenv("ZEROS3_BACKLOG_255_FOCUSED") == "1" {
				counts = counts[:6]
			}
			for _, rows := range counts {
				add := make([]byte, rows*manifestBinChunk)
				for off := 0; off < len(add); {
					off += copy(add[off:], raw)
				}
				// Larger lanes repeat verified real metadata geometry; no claim of newly stored object bytes.
				for _, extend := range []bool{false, true} {
					var base *listRef
					var get listGetter
					if extend {
						base = sm.list
						get = s.listNodeStored(nil)
					}
					before := bytes.Clone(add)
					want, wn, e := listAppend255Stock(base, add, get)
					if e != nil {
						t.Fatal(rows, extend, e)
					}
					for j, b := range builders {
						got, gn, e := b(base, add, get)
						if e != nil || got != want || !reflect.DeepEqual(gn, wn) || !bytes.Equal(before, add) {
							t.Fatal("exact native build", rows, extend, j, e)
						}
					}
					for rep := 0; rep < 4; rep++ {
						order := []int{0, 1}
						if rep%2 == 1 {
							order = []int{1, 0}
						}
						for _, j := range order {
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at := time.Now()
							for i := 0; i < 8; i++ {
								r, n, e := builders[j](base, add, get)
								if e != nil {
									t.Fatal(e)
								}
								runtime.KeepAlive(r)
								runtime.KeepAlive(n)
							}
							d := time.Since(at)
							runtime.ReadMemStats(&b)
							t.Logf("rows=%d extend=%t rep=%d variant=%s wall=%s alloc=%d", rows, extend, rep, fmt.Sprint(j), d, b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
			}
		})
	}
}
