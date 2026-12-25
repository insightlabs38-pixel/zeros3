package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func (st *packState) bestMany485(sums [][32]byte, out []*locRec) {
	var keys [locBatch]*[32]byte
	var which [locBatch]int
	var got [locBatch]*locRec
	for base := 0; base < len(sums); base += locBatch {
		n := min(locBatch, len(sums)-base)
		best := out[base : base+n]
		clear(best)
		for _, ix := range st.levels {
			m := 0
			for k := range n {
				if best[k] == nil || best[k].tier() != tierHot {
					keys[m], which[m] = &sums[base+k], k
					m++
				}
			}
			if m == 0 {
				break
			}
			if ix.run != nil {
				ix.run.run.stats.RowBatches.Add(1)
				var lo, end [locBatch]uint32
				spans := ix.run.fallback.Load() == nil
				if spans {
					ix.run.run.spanN(keys[:m], lo[:m], end[:m])
				}
				for q := range m {
					if spans && lo[q] == end[q] {
						continue // no fingerprint matches: certainly absent
					}
					var r *locRec
					if spans {
						r = st.runFindSpan485(ix.run, keys[q], lo[q], end[q])
					} else {
						r = st.runFind(ix.run, keys[q])
					}
					if r != nil {
						if k := which[q]; best[k] == nil || r.tier() < best[k].tier() {
							best[k] = r
						}
					}
				}
				continue
			}
			ix.findN(keys[:m], got[:m])
			for q := range m {
				r := got[q]
				if r != nil && !st.recLive(r) {
					r = st.find(ix, keys[q]) // a retired primary: its surviving copy, if any
				}
				if k := which[q]; r != nil && (best[k] == nil || r.tier() < best[k].tier()) {
					best[k] = r
				}
			}
		}
	}
}
func (lv *locRunLevel) rowsSpan485(sum *[32]byte, dst []locRec, lo, end uint32) ([]locRec, *locIndex) {
	if fb := lv.fallback.Load(); fb != nil {
		return dst, fb
	}
	n := len(dst)
	hi := end
	var rec locRec
	// Rows sharing a fingerprint are digest-sorted, so a span crowded by
	// digests made to collide in it is searched in a logarithmic number of
	// row reads before the matching rows are read in order.
	for hi-lo > 4 {
		m := lo + (hi-lo)/2
		if err := lv.run.readRow(m, &rec); err != nil {
			return dst[:n], lv.rebuild(err)
		}
		if bytes.Compare(rec.sum[:], sum[:]) < 0 {
			lo = m + 1
		} else {
			hi = m + 1 // row m may be the first match
			if rec.sum != *sum {
				hi = m
			}
		}
	}
	for i := lo; i < end; i++ {
		if err := lv.run.readRow(i, &rec); err != nil {
			return dst[:n], lv.rebuild(err)
		}
		if c := bytes.Compare(rec.sum[:], sum[:]); c > 0 {
			break
		} else if c == 0 && lv.rebind(&rec) {
			dst = append(dst, rec)
		}
	}
	if len(dst)-n > 1 {
		slices.SortFunc(dst[n:], func(a, b locRec) int { return cmpLocRec(&a, &b) })
	}
	return dst, nil
}
func (st *packState) runFindSpan485(lv *locRunLevel, sum *[32]byte, lo, end uint32) *locRec {
	var buf [4]locRec
	rows, fb := lv.rowsSpan485(sum, buf[:0], lo, end)
	if fb != nil {
		return st.find(fb, sum)
	}
	for i := range rows {
		if st.recLive(&rows[i]) {
			r := rows[i]
			return &r
		}
	}
	return nil
}

func TestBacklogRunSpan485(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var data [][]byte
	for _, path := range []string{"elf116-corpus/rg-15.1.0.elf", "dex111-corpus/calendar-25.dex", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"} {
		b, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		data = append(data, b)
		t.Logf("source=%s sha=%x", path, sha256.Sum256(b))
	}
	rows := [][]byte{}
	seen := map[[32]byte]bool{}
	for _, b := range data {
		for i := 0; i+64 <= len(b) && len(rows) < 150000; i += 64 {
			q := b[i : i+64]
			h := sha256.Sum256(q)
			if !seen[h] {
				seen[h] = true
				rows = append(rows, q)
			}
		}
	}
	if len(rows) < 140000 {
		t.Fatal("distinct corpus", len(rows))
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	dir := t.TempDir()
	var packs []packInfo
	var levels []*locIndex
	var positives [][32]byte
	// Actual native persisted runs; overlap adjacent windows, multiple tiers.
	for i := 0; i < 8; i++ {
		first := i * 15000
		last := first + min(25000, len(rows)-first)
		tt := tierWarm
		if i%3 == 1 {
			tt = tierHot
		}
		p, ix, keys := lookup146MakeRun(t, s, dir, fmt.Sprintf("r%016x.zlr", i+1), uint32(i), tt, rows[first:last])
		packs = append(packs, p)
		levels = append(levels, ix)
		positives = append(positives, keys...)
	}
	for _, nr := range []int{2, 8} {
		st := &packState{packs: packs, levels: levels[:nr]}
		for _, mode := range []string{"hit", "mixed", "miss"} {
			t.Run(fmt.Sprintf("%d/%s", nr, mode), func(t *testing.T) {
				const n = 120000
				q := make([][32]byte, n)
				want := make([]packLoc, n)
				valid := make([]bool, n)
				for i := range q {
					q[i] = positives[i*7919%(nr*25000)]
					if mode == "miss" || mode == "mixed" && i%2 == 0 {
						var k [16]byte
						binary.LittleEndian.PutUint64(k[:], uint64(i))
						copy(k[8:], []byte("benign-q"))
						q[i] = sha256.Sum256(k[:])
					}
					r := st.best(&q[i])
					if r != nil {
						want[i] = r.loc()
						valid[i] = true
						if i%2048 == 0 {
							body, e := st.readPacked(q[i], want[i])
							if e != nil || sha256.Sum256(body) != q[i] {
								t.Fatal("native packed body", e)
							}
						}
					}
				}
				check := func(out []*locRec, start int) {
					for i, r := range out {
						if (r != nil) != valid[start+i] || r != nil && r.loc() != want[start+i] {
							t.Errorf("lookup mismatch at %d", start+i)
							return
						}
					}
				}
				out := make([]*locRec, n)
				st.bestMany(q, out)
				check(out, 0)
				st.bestMany485(q, out)
				check(out, 0)
				var wg sync.WaitGroup
				for i := 0; i < 4; i++ {
					wg.Add(1)
					go func(i int) {
						defer wg.Done()
						lo := i * 2000
						dst := make([]*locRec, 2000)
						st.bestMany485(q[lo:lo+2000], dst)
						check(dst, lo)
					}(i)
				}
				wg.Wait()
				reads := func() int64 {
					var n int64
					for _, ix := range st.levels {
						n += ix.run.run.stats.RowsRead.Load()
					}
					return n
				}
				for rep := 0; rep < 5; rep++ {
					for _, candidate := range []bool{rep%2 == 1, rep%2 == 0} {
						clear(out)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						n0 := reads()
						if candidate {
							st.bestMany485(q, out)
						} else {
							st.bestMany(q, out)
						}
						elapsed := time.Since(at)
						r := reads() - n0
						runtime.ReadMemStats(&b)
						check(out, 0)
						t.Logf("runs=%d mode=%s rep=%d candidate=%t reads=%d ns_per_query=%.2f bytes_per_query=%.2f allocs_per_query=%.3f", nr, mode, rep, candidate, r, float64(elapsed.Nanoseconds())/n, float64(b.TotalAlloc-a.TotalAlloc)/n, float64(b.Mallocs-a.Mallocs)/n)
					}
				}
			})
		}
	}
}
