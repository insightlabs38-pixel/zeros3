package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu906() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type trace906 struct {
	calls, bytes int64
	h            hash.Hash
}
type reader906 struct {
	src   io.ReaderAt
	i     int
	trace *trace906
}

func (r reader906) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.src.ReadAt(p, off)
	r.trace.calls++
	r.trace.bytes += int64(len(p))
	if h := r.trace.h; h != nil {
		var b [32]byte
		binary.LittleEndian.PutUint64(b[:], uint64(r.i))
		binary.LittleEndian.PutUint64(b[8:], uint64(off))
		binary.LittleEndian.PutUint64(b[16:], uint64(len(p)))
		binary.LittleEndian.PutUint64(b[24:], uint64(n))
		h.Write(b[:])
	}
	return n, e
}

// Private once-per-query storage for only buffers passed to native ReaderAt.
type lookupScratch906 struct {
	bounds [8]byte
	entry  [authSimilarityMaxEntry]byte
	raw    [authSimilarityRunScanLimit * authSimilarityMaxEntry]byte
}

func (r *authSimilarityRun) lookupNewest906(feature uint64, limit int, scratch *lookupScratch906) ([]uint32, error) {
	bucket := feature >> (64 - r.prefix)
	want := feature & r.mask
	if limit <= 0 {
		return nil, nil
	}
	var start, end uint32
	if r.directory != nil {
		start, end = r.directory[bucket], r.directory[bucket+1]
	} else {
		bounds := &scratch.bounds
		if _, err := r.src.ReadAt(bounds[:], int64(r.header)+int64(bucket)*4); err != nil {
			return nil, err
		}
		start, end = binary.LittleEndian.Uint32(bounds[:]), binary.LittleEndian.Uint32(bounds[4:])
		if start > end || end > r.count {
			return nil, fmt.Errorf("%w: bucket directory changed after verification", errAuthSimilarityRun)
		}
	}
	limit = min(limit, authSimilarityRunScanLimit)
	if end-start > authSimilarityRunScanLimit {
		// Only the newest matches are needed. Find their upper bound, then
		// read a bounded suffix which may also contain preceding features.
		lo, hi := start, end
		entry := &scratch.entry
		for lo < hi {
			mid := lo + (hi-lo)/2
			if _, err := r.src.ReadAt(entry[:r.entry], r.base+int64(mid)*int64(r.entry)); err != nil {
				return nil, err
			}
			got, _, valid := r.posting(entry[:r.entry])
			if !valid {
				return nil, fmt.Errorf("%w: feature changed during lookup", errAuthSimilarityRun)
			}
			if got <= want {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		end = lo
		start = end - min(end-start, uint32(limit))
	}
	n := int(end - start)
	if n == 0 {
		return nil, nil
	}
	raw := &scratch.raw
	if _, err := r.src.ReadAt(raw[:n*r.entry], r.base+int64(start)*int64(r.entry)); err != nil {
		return nil, err
	}
	var matches [authSimilarityRunScanLimit]uint32
	ids := matches[:0]
	var prev uint32
	for i := range n {
		at := i * r.entry
		got, id, valid := r.posting(raw[at : at+r.entry])
		if !valid {
			return nil, fmt.Errorf("%w: feature changed during lookup", errAuthSimilarityRun)
		}
		if got != want {
			continue
		}
		if id <= prev {
			return nil, fmt.Errorf("%w: posting changed during lookup", errAuthSimilarityRun)
		}
		ids = append(ids, id)
		prev = id
	}
	if len(ids) == 0 {
		return nil, nil
	}
	return slices.Clone(ids[max(0, len(ids)-limit):]), nil
}

func (q *authSimilarityQuery) postingWindow906(feature uint64, limit int) ([]uint32, error) {
	scanLimit := min(limit+len(q.report.retired), authSimilarityRunScanLimit)
	var best []uint32
	var scratch lookupScratch906
	for i := len(q.runs) - 1; i >= 0; i-- {
		run := q.runs[i]
		if len(best) == scanLimit && run.highestID <= best[0] {
			continue
		}
		ids, err := run.lookupNewest906(feature, scanLimit, &scratch)
		if err != nil {
			return nil, err
		}
		best = append(best, ids...)
		slices.Sort(best)
		best = slices.Compact(best)
		if len(best) > scanLimit {
			copy(best, best[len(best)-scanLimit:])
			best = best[:scanLimit]
		}
	}
	best = slices.DeleteFunc(best, func(id uint32) bool {
		_, retired := slices.BinarySearch(q.report.retired, id)
		return retired
	})
	return best[max(0, len(best)-limit):], nil
}

func TestBacklogPostScratch906(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_SEAL", "off")
	root := os.Getenv("ZEROS3_BACKLOG_906_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("b"))
	const n = 2048
	want := map[string][]byte{}
	for i := 0; i < n; i++ {
		k := fmt.Sprintf("k%05d", i)
		at := i * 1193 % (len(raw) - 4096)
		b := raw[at : at+4096]
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
		want[k] = b
	}
	initial, e := s.buildAuthSimilarityStage()
	must(e)
	must(s.publishAuthSimilarityStage(filepath.Base(initial.Directory)))
	for i := 0; i < n/4; i++ {
		k := fmt.Sprintf("k%05d", i*2)
		must(s.DeleteObject("b", k))
		delete(want, k)
	}
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	next, e := s.refreshAuthSimilarityStage()
	must(e)
	must(s.publishAuthSimilarityStage(filepath.Base(next.Directory)))
	report, e := s.readAuthSimilarityCurrent()
	must(e)
	must(s.checkAuthSimilarityFence(report))
	if report.Tombstones == 0 {
		t.Fatal("actual retired native IDs required")
	}
	var entries []authSimilarityEntry
	for _, run := range report.Runs {
		entries, e = appendAuthSimilarityRunEntries(filepath.Join(report.Directory, run.Name), report.Generation, run, entries)
		must(e)
	}
	if len(entries) == 0 {
		t.Fatal("native postings missing")
	}
	counts := map[uint64]int{}
	for _, v := range entries {
		counts[v.feature]++
	}
	features := make([]uint64, 0, len(counts))
	for f := range counts {
		features = append(features, f)
	}
	slices.Sort(features)
	hot := slices.Clone(features)
	slices.SortFunc(hot, func(a, b uint64) int {
		if counts[a] > counts[b] {
			return -1
		}
		if counts[a] < counts[b] {
			return 1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	t.Logf("actual906 objects=%d live=%d retired=%d postings=%d distinct=%d topfrequency=%d", report.Objects, report.LiveObjects, report.Tombstones, len(entries), len(features), counts[hot[0]])
	cat, e := os.ReadFile(filepath.Join(report.Directory, "catalog.zsc"))
	must(e)
	for _, parts := range []int{1, 8, 32, 64} {
		t.Run(fmt.Sprint(parts), func(t *testing.T) {
			d := t.TempDir()
			must(writeFileDurable(d, filepath.Join(d, "catalog.zsc"), cat))
			r := report
			r.Directory = d
			r.Runs = nil
			by := make([][]authSimilarityEntry, parts)
			for _, v := range entries {
				i := int(uint64(v.id-1) * uint64(parts) / uint64(report.Objects))
				by[i] = append(by[i], v)
			}
			for _, v := range by {
				if len(v) == 0 {
					continue
				}
				x, e := writeAuthSimilarityStageRun(d, r.Generation, v)
				must(e)
				r.Runs = append(r.Runs, x)
			}
			must(s.checkAuthSimilarityFence(r))
			q, e := openAuthSimilarityQuery(r)
			must(e)
			defer q.close()
			if len(q.runs) != parts {
				t.Fatal("actual native run geometry", len(q.runs), parts)
			}
			tr := trace906{}
			for i, run := range q.runs {
				run.src = reader906{run.src, i, &tr}
			}
			for _, profile := range []string{"hot", "uniform", "mixed"} {
				var fs []uint64
				for i := 0; i < 256; i++ {
					f := features[i*2654435761%len(features)]
					if profile == "hot" {
						f = hot[i%min(16, len(hot))]
					}
					if profile == "mixed" && i%4 == 0 {
						f = uint64(i) * 0x9e3779b97f4a7c15
						for counts[f] > 0 {
							f++
						}
					}
					fs = append(fs, f)
				}
				for _, lim := range []int{4, 64} {
					var gold [][]uint32
					var hashGold []byte
					var before [2]int64
					for rep := 0; rep < 4; rep++ {
						for j := 0; j < 2; j++ {
							mode := (rep + j) % 2
							tr.calls, tr.bytes = 0, 0
							tr.h = nil
							if rep == 0 {
								tr.h = sha256.New()
							}
							runtime.GC()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							at, cpu := time.Now(), cpu906()
							for i, f := range fs {
								var got []uint32
								var e error
								if mode == 0 {
									got, e = q.postingWindow(f, lim)
								} else {
									got, e = q.postingWindow906(f, lim)
								}
								must(e)
								if rep == 0 && mode == 0 {
									gold = append(gold, slices.Clone(got))
								} else if !slices.Equal(gold[i], got) {
									t.Fatal("exact ordered native posting results", parts, profile, lim, i)
								}
							}
							wall, spent := time.Since(at), cpu906()-cpu
							runtime.ReadMemStats(&b)
							if rep == 0 && mode == 0 {
								before = [2]int64{tr.calls, tr.bytes}
								hashGold = tr.h.Sum(nil)
							} else if before != [2]int64{tr.calls, tr.bytes} {
								t.Fatal("actual exact lookup geometry")
							}
							if rep == 0 && mode == 1 && !bytes.Equal(hashGold, tr.h.Sum(nil)) {
								t.Fatal("ordered actual ReadAt trace changed")
							}
							t.Logf("scratch906 parts=%d profile=%s lim=%d pair=%d mode=%d queries=%d readcalls=%d readbytes=%d alloc=%d cpu=%s wall=%s", parts, profile, lim, rep, mode, len(fs), tr.calls, tr.bytes, b.TotalAlloc-a.TotalAlloc, spent, wall)
						}
					}
				}
			}
		})
	}
	for k, w := range want {
		_, sm, e := s.headServed("b", k)
		must(e)
		b, e := s.readServedRange(sm, 0, int64(len(w)))
		must(e)
		if !bytes.Equal(b, w) {
			t.Fatal("actual native live source")
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal("native deep", deep.Issues)
	}
}
