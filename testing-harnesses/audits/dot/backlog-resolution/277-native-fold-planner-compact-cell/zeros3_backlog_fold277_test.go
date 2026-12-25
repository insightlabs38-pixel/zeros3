package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogFold277Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, keys := range []int{16, 512, 4096} {
		t.Run(fmt.Sprint(keys), func(t *testing.T) {
			// Actual sealed native journal rows, no folding policy changes in fixture.
			t.Setenv("ZEROS3_JOURNAL_FOLD", "off")
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 4096; i++ {
				p := i * 7919 % (len(raw) - 2048)
				body := raw[p : p+512+i%1024]
				if _, e = seal199Put(s, "b", fmt.Sprint(i%keys), body, "application/octet-stream", nil); e != nil {
					t.Fatal(e)
				}
				if i == 2047 {
					s.sealSegments()
					if _, e = s.maintainJournalSeal(1); e != nil {
						t.Fatal(e)
					}
				}

			}
			// Additional real append/delete/overwrite rows, preserving normal native writer semantics.
			for i := 0; i < 8; i++ {
				key := fmt.Sprintf("append-%d", i)
				for j := 0; j < 3; j++ {
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: key, off: int64(j * 512), size: 512, id: fmt.Sprintf("%d/%d", i, j)}, bytes.NewReader(raw[i*4096+j*512:i*4096+(j+1)*512]))
					done()
					if e != nil || o.size != int64((j+1)*512) {
						t.Fatal("append", i, j, e)
					}
				}
				if i%2 == 0 {
					if e = s.DeleteObject("b", key); e != nil {
						t.Fatal(e)
					}
				} else {
					if _, e = seal199Put(s, "b", key, raw[i*4096:i*4096+640], "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
			}
			s.sealSegments()
			if _, e = s.maintainJournalSeal(1); e != nil {
				t.Fatal(e)
			}
			st := s.journal.log.st.Load()
			if st == nil || len(st.segs) < 2 {
				t.Fatal("actual sealed journal not present")
			}
			if _, e = s.foldExcess(st); e != nil {
				t.Fatal(e)
			}
			var rows int64
			for _, seg := range st.segs {
				rows += seg.stat.rows
			}
			s.mu.Lock()
			live := 0
			for _, b := range s.buckets {
				live += int(b.count)
			}
			s.mu.Unlock()
			actual, e := s.planFold(st, 0, len(st.segs))
			if e != nil {
				t.Fatal(e)
			}
			ref, e := s.planFold277Stock(st, 0, len(st.segs))
			if e != nil || !reflect.DeepEqual(actual, ref) {
				t.Fatal("exact compact plan", e)
			}
			for _, window := range [][2]int{{0, 1}, {1, len(st.segs)}} {
				for _, n := range []int64{foldPassRows, 256} {
					old := foldPassRows
					foldPassRows = n
					a, e := s.planFold(st, window[0], window[1])
					b, ee := s.planFold277Stock(st, window[0], window[1])
					foldPassRows = old
					if e != nil || ee != nil || !reflect.DeepEqual(a, b) {
						t.Fatal("partial or multipass plan", window, n, e, ee)
					}
				}
			}
			t.Logf("actual live_keys=%d rows=%d segments=%d input=%d saved=%d", live, rows, len(st.segs), actual.in, actual.saved)
			hints := []int{-1, 1}
			for rep := 0; rep < 4; rep++ {
				for j := range hints {
					hint := hints[(rep+j)%len(hints)]
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					for i := 0; i < 16; i++ {
						var plan *foldPlan
						var e error
						if hint < 0 {
							plan, e = s.planFold(st, 0, len(st.segs))
						} else {
							plan, e = s.planFold277Stock(st, 0, len(st.segs))
						}
						if e != nil {
							t.Fatal(e)
						}
						runtime.KeepAlive(plan)
					}
					d := time.Since(at)
					runtime.ReadMemStats(&b)
					t.Logf("keys=%d rows=%d rep=%d hint=%d wall=%s alloc=%d objects=%d", keys, rows, rep, hint, d, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if keys < 4096 {
				fr, e := sealJournalStoreFold(dir, true, true, 1)
				if e != nil || fr.Seal.Fold == nil || fr.Seal.Fold.Runs < 1 || fr.Seal.Fold.Error != "" {
					t.Fatal("actual folded publication", e, fr.Seal.Fold)
				}
				t.Logf("actual folded runs=%d rows=%d kept=%d", fr.Seal.Fold.Runs, fr.Seal.Fold.Rows, fr.Seal.Fold.RowsKept)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for k := 0; k < keys; k++ {
				i := k + (4095-k)/keys*keys
				p := i * 7919 % (len(raw) - 2048)
				_, m, e := s.headServed("b", fmt.Sprint(k))
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(512+i%1024))
				if e != nil || !bytes.Equal(got, raw[p:p+512+i%1024]) {
					t.Fatal("folded live bytes", k, e)
				}
			}
			for i := 0; i < 8; i++ {
				key := fmt.Sprintf("append-%d", i)
				if i%2 == 0 {
					if _, e = s.lookupObject("b", key); !errors.Is(e, errNoSuchKey) {
						t.Fatal("deleted root", key, e)
					}
				} else {
					_, m, e := s.headServed("b", key)
					if e != nil {
						t.Fatal(e)
					}
					got, e := s.readServedRange(m, 0, 640)
					if e != nil || !bytes.Equal(got, raw[i*4096:i*4096+640]) {
						t.Fatal("overwrite", key, e)
					}
				}
			}
			v, e = s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}

		})
	}
}
