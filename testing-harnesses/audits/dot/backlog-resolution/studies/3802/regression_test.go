package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

func TestBacklogActualJournalTransactions3802(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	for _, profile := range []string{"increasing", "plateau", "oscillating"} {
		t.Run(profile, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			must(s.CreateBucket("actual"))
			for i := 0; i < 64; i++ {
				_, e = s.PutObject("actual", fmt.Sprintf("src/%03d", i), src[i*4096:(i+1)*4096], "application/octet-stream", nil)
				must(e)
			}
			expected := map[string]int{}
			for g := 0; g < 64; g++ {
				count := 32
				if profile == "increasing" {
					count = g + 1
				} else if profile == "oscillating" {
					count = 1 + (g*17)%64
				}
				var ops []TransactionChange
				for i := 0; i < count; i++ {
					key := fmt.Sprintf("dest/%03d/%03d", g, i)
					ops = append(ops, TransactionChange{Copy: fmt.Sprintf("s3://actual/src/%03d", i), To: "s3://actual/" + key})
					expected[key] = i
				}
				res, e := s.Transact(context.Background(), TransactionRequest{Version: 1, Do: ops})
				must(e)
				if res.Written != int64(count) {
					t.Fatal("actual transaction written", g, res.Written, count)
				}
			}
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			var keys []string
			for k := range expected {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				_, b, e := s.GetObject("actual", k)
				must(e)
				i := expected[k]
				if !bytes.Equal(b, src[i*4096:(i+1)*4096]) {
					t.Fatal("actual transaction body", k)
				}
			}
			z, e := s.Verify(true)
			must(e)
			if !z.OK() {
				t.Fatal(z.Issues)
			}
			must(s.Close())
			f, e := os.Open(filepath.Join(dir, "journal", "visibility.log"))
			must(e)
			defer f.Close()
			st, e := f.Stat()
			must(e)
			_, _, e = journalGroupHeader(f)
			must(e)
			stockCap, growCap, groups := 0, 0, 0
			var stockTotal, growTotal int64
			var sizes []int
			for at := int64(journalGroupFile); at < st.Size(); {
				var h [journalGroupBegin]byte
				_, e = f.ReadAt(h[:], at)
				must(e)
				sz := int(binary.BigEndian.Uint32(h[4:]))
				if sz < journalGroupBegin+journalGroupFooter || sz > maxJournalGroup || int64(sz) > st.Size()-at {
					t.Fatal("actual group geometry")
				}
				sizes = append(sizes, sz)
				if sz > stockCap {
					stockCap = sz
					stockTotal += int64(stockCap)
				}
				if sz > growCap {
					growCap = max(sz, min(maxJournalGroup, growCap+growCap/2))
					growTotal += int64(growCap)
				}
				groups++
				at += int64(sz)
			}
			t.Logf("actual %s published objects=%d groups=%d cap total=%d/%d retained=%d/%d last=%v", profile, len(expected), groups, stockTotal, growTotal, stockCap, growCap, sizes[max(0, len(sizes)-8):])
			type result struct {
				scan    journalScan
				pos     journalGroupPos
				digest  [32]byte
				records int
				alloc   uint64
				wall    time.Duration
			}
			run := func(grow, keep bool) (r result) {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				beg := time.Now()
				h := sha256.New()
				cb := func(row journalRecord) error {
					var p [17]byte
					binary.LittleEndian.PutUint64(p[:8], row.seq)
					p[8] = row.recType
					binary.LittleEndian.PutUint64(p[9:], uint64(len(row.payload)))
					h.Write(p[:])
					h.Write(row.payload)
					r.records++
					return nil
				}
				var ae, e error
				if grow {
					r.scan, r.pos, ae, e = scanJournalGroups(f, 0, st.Size(), 0, keep, cb)
				} else {
					r.scan, r.pos, ae, e = scanJournalGroupsStock3802(f, 0, st.Size(), 0, keep, cb)
				}
				must(e)
				must(ae)
				if r.scan.Damage != nil {
					t.Fatal(r.scan.Damage)
				}
				h.Sum(r.digest[:0])
				r.wall = time.Since(beg)
				runtime.ReadMemStats(&b)
				r.alloc = b.TotalAlloc - a.TotalAlloc
				return
			}
			for _, keep := range []bool{false, true} {
				for rep := 0; rep < 4; rep++ {
					var a, b result
					if rep%2 == 0 {
						a = run(false, keep)
						b = run(true, keep)
					} else {
						b = run(true, keep)
						a = run(false, keep)
					}
					if !reflect.DeepEqual(a.scan, b.scan) || a.pos != b.pos || a.digest != b.digest || a.records != b.records {
						t.Fatal("exact native scan", profile, keep)
					}
					if profile=="increasing" && b.alloc>=a.alloc{t.Fatal("actual increasing allocation did not improve",a.alloc,b.alloc)}
t.Logf("actual %s keep=%t pair=%d records=%d alloc=%d/%d wall=%s/%s", profile, keep, rep, a.records, a.alloc, b.alloc, a.wall, b.wall)
				}
			}
		})
	}
}
