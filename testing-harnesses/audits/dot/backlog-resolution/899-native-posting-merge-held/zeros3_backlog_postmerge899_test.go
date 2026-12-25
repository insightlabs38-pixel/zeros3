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

func cpu899() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type trace899 struct {
	calls, bytes int64
	h            hash.Hash
}
type reader899 struct {
	src   io.ReaderAt
	i     int
	trace *trace899
}

func (r reader899) ReadAt(p []byte, off int64) (int, error) {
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

// Reference preserves each exact run lookup, retirement handling and global scan cap.
// Both inputs are ascending unique owned IDs produced by original verified lookup.
func posting899(q *authSimilarityQuery, feature uint64, limit int) ([]uint32, error) {
	scan := min(limit+len(q.report.retired), authSimilarityRunScanLimit)
	var best []uint32
	var scratch [authSimilarityRunScanLimit]uint32
	for i := len(q.runs) - 1; i >= 0; i-- {
		run := q.runs[i]
		if len(best) == scan && run.highestID <= best[0] {
			continue
		}
		ids, e := run.lookupNewest(feature, scan)
		if e != nil {
			return nil, e
		}
		if len(ids) == 0 {
			continue
		}
		if len(best) == 0 {
			best = ids
			continue
		}
		a, b, at := len(best)-1, len(ids)-1, scan
		for at > 0 && (a >= 0 || b >= 0) {
			var v uint32
			if b < 0 || a >= 0 && best[a] > ids[b] {
				v = best[a]
				a--
			} else if a < 0 || ids[b] > best[a] {
				v = ids[b]
				b--
			} else {
				v = best[a]
				a--
				b--
			}
			at--
			scratch[at] = v
		}
		best = append(best[:0], scratch[at:scan]...)
	}
	best = slices.DeleteFunc(best, func(id uint32) bool { _, retired := slices.BinarySearch(q.report.retired, id); return retired })
	return best[max(0, len(best)-limit):], nil
}
func TestBacklogPostMerge899(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_SEAL", "off")
	root := os.Getenv("ZEROS3_BACKLOG_899_ROOT")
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
	t.Logf("actual899 objects=%d live=%d retired=%d postings=%d distinct=%d topfrequency=%d", report.Objects, report.LiveObjects, report.Tombstones, len(entries), len(features), counts[hot[0]])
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
			tr := trace899{}
			for i, run := range q.runs {
				run.src = reader899{run.src, i, &tr}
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
							at, cpu := time.Now(), cpu899()
							for i, f := range fs {
								var got []uint32
								var e error
								if mode == 0 {
									got, e = q.postingWindow(f, lim)
								} else {
									got, e = posting899(q, f, lim)
								}
								must(e)
								if rep == 0 && mode == 0 {
									gold = append(gold, slices.Clone(got))
								} else if !slices.Equal(gold[i], got) {
									t.Fatal("exact ordered native posting results", parts, profile, lim, i)
								}
							}
							wall, spent := time.Since(at), cpu899()-cpu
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
							t.Logf("merge899 parts=%d profile=%s lim=%d pair=%d mode=%d queries=%d readcalls=%d readbytes=%d alloc=%d cpu=%s wall=%s", parts, profile, lim, rep, mode, len(fs), tr.calls, tr.bytes, b.TotalAlloc-a.TotalAlloc, spent, wall)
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
