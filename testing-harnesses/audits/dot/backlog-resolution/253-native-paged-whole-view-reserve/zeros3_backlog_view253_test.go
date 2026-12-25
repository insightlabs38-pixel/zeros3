package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogView253WholeAndRange(t *testing.T) {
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
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(len(body))}, bytes.NewReader(body))
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 4; i++ {
				extra := src[i*4096 : (i+1)*4096]
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(len(extra))}, bytes.NewReader(extra))
				if e != nil {
					t.Fatal(e)
				}
				body = append(body, extra...)
			}
			_, sm, e := s.headServed("b", "log")
			if e != nil || sm.list == nil {
				t.Fatal("native paged manifest", e)
			}
			type span struct{ from, to int64 }
			total := int64(len(body))
			r := rand.New(rand.NewSource(253))
			ranges := []span{{0, total}, {0, sm.base}, {sm.base, total}, {max(0, sm.base-4096), total}}
			for i := 0; i < 80; i++ {
				from := r.Int63n(total)
				ranges = append(ranges, span{from, min(total, from+int64(1+r.Intn(2<<20)))})
			}
			for _, p := range ranges {
				a, e := s.listView253Stock(sm, p.from, p.to)
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.listView(sm, p.from, p.to)
				if e != nil || !reflect.DeepEqual(a, b) {
					t.Fatal("different view", p, e)
				}
				if p.to-p.from <= 2<<20 {
					out, e := s.readServedRange(sm, p.from, p.to)
					if e != nil || !bytes.Equal(out, body[p.from:p.to]) {
						t.Fatal("native read", p, e)
					}
				}
			}
			var wg sync.WaitGroup
			for worker := 0; worker < 4; worker++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for _, p := range ranges[worker : worker+12] {
						a, e := s.listView253Stock(sm, p.from, p.to)
						if e != nil {
							t.Error(e)
							return
						}
						b, e := s.listView(sm, p.from, p.to)
						if e != nil || !reflect.DeepEqual(a, b) {
							t.Errorf("concurrent view %v %v", p, e)
							return
						}
					}
				}()
			}
			wg.Wait()
			h := sha256.New()
			want := sha256.Sum256(body)
			if e := s.eachServed(sm, 0, total, func(b []byte) { h.Write(b) }); e != nil || !bytes.Equal(h.Sum(nil), want[:]) {
				t.Fatal("native whole stream", e)
			}
			t.Logf("family=%s tree_rows=%d total=%d", filepath.Base(v.path), sm.list.rows, total)
			for _, p := range []span{{0, total}, {0, sm.base}, {sm.base, total}, {0, min(total, 16<<20)}} {
				for rep := 0; rep < 4; rep++ {
					for _, candidate := range []bool{rep%2 == 1, rep%2 == 0} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						for i := 0; i < 128; i++ {
							var v *servedManifest
							var e error
							if candidate {
								v, e = s.listView(sm, p.from, p.to)
							} else {
								v, e = s.listView253Stock(sm, p.from, p.to)
							}
							if e != nil {
								t.Fatal(e)
							}
							runtime.KeepAlive(v)
						}
						d := time.Since(at)
						runtime.ReadMemStats(&b)
						t.Logf("span=%s rep=%d candidate=%t time=%s alloc=%d", fmt.Sprint(p), rep, candidate, d, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
