package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type proofFault2494 struct {
	body    []byte
	off     int64
	n, hits int
	change  bool
}

func (r *proofFault2494) ReadAt(p []byte, off int64) (int, error) {
	if off == r.off && len(p) == r.n {
		r.hits++
		if r.hits == 2 && !r.change {
			return 0, io.ErrUnexpectedEOF
		}
	}
	n, e := bytes.NewReader(r.body).ReadAt(p, off)
	if r.change && off == r.off && len(p) == r.n && r.hits == 2 && n > 0 {
		p[n-1] ^= 1
	}
	return n, e
}
func TestBacklogNativeParquetZstdProof2494(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2494/data"
	v, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	var rows []struct {
		Name, Codec, SHA256, Source string
		Size, Rows, Page            int
	}
	must(json.Unmarshal(v, &rows))
	lim := repStructuredParquetLimits()
	type result struct {
		recipe []byte
		sizes  repPQSizes
		stats  repPQStats
		parts  map[repPQID][]byte
		hash   [32]byte
	}
	encode := func(r io.ReaderAt, n int, stock bool) (result, error) {
		var z result
		z.parts = map[repPQID][]byte{}
		var e error
		z.recipe, z.sizes, z.stats, e = repPQEncode(r, int64(n), repPQOptions{Limits: lim, Target: 4 << 10, noZProof: stock}, func(_ string, id repPQID, b []byte) error {
			if sha256.Sum256(b) != id {
				return fmt.Errorf("component identity")
			}
			if old, ok := z.parts[id]; ok && !bytes.Equal(old, b) {
				return fmt.Errorf("component bytes differ")
			}
			if _, ok := z.parts[id]; !ok {
				z.parts[id] = bytes.Clone(b)
			}
			return nil
		})
		z.hash = sha256.Sum256(z.recipe)
		return z, e
	}
	var bodies [][]byte
	var expected [][32]byte
	for _, q := range rows {
		body, e := os.ReadFile(filepath.Join(dir, q.Name))
		must(e)
		if len(body) != q.Size || fmt.Sprintf("%x", sha256.Sum256(body)) != q.SHA256 || q.Source != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
			t.Fatal("actual producer fixture")
		}
		var oracle *result
		for rep := range 2 {
			order := []bool{true, false}
			if rep == 1 {
				order = []bool{false, true}
			}
			for _, stock := range order {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				st := time.Now()
				z, e := encode(bytes.NewReader(body), len(body), stock)
				must(e)
				wall := time.Since(st)
				runtime.ReadMemStats(&b)
				if oracle == nil {
					oracle = &z
				}
				if !reflect.DeepEqual(*oracle, z) {
					t.Fatal("native recipe/stats/members differ", q.Name)
				}
				var out bytes.Buffer
				must(repPQDecode(&out, z.recipe, func(id repPQID) ([]byte, error) {
					b, ok := z.parts[id]
					if !ok {
						return nil, fmt.Errorf("missing")
					}
					return b, nil
				}, lim))
				if !bytes.Equal(out.Bytes(), body) {
					t.Fatal("actual whole native original")
				}
				t.Logf("single file=%s stock=%v repetition=%d bytes=%d allocation=%d wall=%s", q.Name, stock, rep, len(body), b.TotalAlloc-a.TotalAlloc, wall)
			}
		}
		if q.Codec == "zstd" {
			f, e := repPQOpen(bytes.NewReader(body), int64(len(body)), lim)
			must(e)
			actual := repPQNewAnalyzer(bytes.NewReader(body), f, lim)
			receipts, hits := 0, 0
			var page *repPQPage
			for i := range f.RowGroups {
				for j := range f.RowGroups[i].Chunks {
					ch := &f.RowGroups[i].Chunks[j]
					p, e := actual.Chunk(ch, nil, nil)
					must(e)
					if p.Opaque {
						continue
					}
					receipts += len(p.zproofs)
					if page == nil {
						for k := range p.Pages {
							if _, ok := p.zproofs[k]; ok {
								copy := p.Pages[k].Page
								page = &copy
								break
							}
						}
					}
					old := actual.zProofHits
					_, e = actual.Chunk(ch, p, nil)
					must(e)
					hits += actual.zProofHits - old
				}
			}
			if receipts == 0 || hits != receipts || page == nil {
				t.Fatal("actual proof reuse not exercised", q.Name, receipts, hits)
			}
			t.Logf("actual page proof receipts=%d hits=%d source=%s", receipts, hits, q.Name)
			for _, change := range []bool{false, true} {
				sr, cr := &proofFault2494{body: body, off: page.PayloadOff(), n: int(page.Comp), change: change}, &proofFault2494{body: body, off: page.PayloadOff(), n: int(page.Comp), change: change}
				a, ae := encode(sr, len(body), true)
				b, be := encode(cr, len(body), false)
				if sr.hits < 2 || cr.hits < 2 {
					t.Fatal("late source control not exercised")
				}
				if (ae == nil) != (be == nil) || ae != nil && ae.Error() != be.Error() || !reflect.DeepEqual(a, b) {
					t.Fatal("late actual source read/proof fallback differs", change, ae, be)
				}
				t.Logf("actual later payload control source=%s change=%v stockErr=%v candidateErr=%v exact", q.Name, change, ae, be)
			}
		}
		if q.Rows > 20000 {
			bodies = append(bodies, body)
			expected = append(expected, oracle.hash)
		}
	}
	if len(bodies) != 2 {
		t.Fatal("actual larger controls")
	}
	rss := func() uint64 {
		b, e := os.ReadFile("/proc/self/status")
		if e != nil {
			return 0
		}
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "VmRSS:") {
				x := strings.Fields(l)
				if len(x) >= 2 {
					n, _ := strconv.ParseUint(x[1], 10, 64)
					return n * 1024
				}
			}
		}
		return 0
	}
	for rep := range 2 {
		order := []bool{true, false}
		if rep == 1 {
			order = []bool{false, true}
		}
		for _, stock := range order {
			runtime.GC()
			baseRSS := rss()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			stop := make(chan struct{})
			done := make(chan [2]uint64, 1)
			go func() {
				peakRSS, peakHeap := baseRSS, a.HeapAlloc
				tick := time.NewTicker(5 * time.Millisecond)
				defer tick.Stop()
				for {
					select {
					case <-stop:
						done <- [2]uint64{peakRSS, peakHeap}
						return
					case <-tick.C:
						var q runtime.MemStats
						runtime.ReadMemStats(&q)
						peakRSS = max(peakRSS, rss())
						peakHeap = max(peakHeap, q.HeapAlloc)
					}
				}
			}()
			start := time.Now()
			var wg sync.WaitGroup
			errs := make(chan error, 4)
			for i := range 4 {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					k := i % len(bodies)
					res, e := encode(bytes.NewReader(bodies[k]), len(bodies[k]), stock)
					if e == nil && res.hash != expected[k] {
						e = fmt.Errorf("concurrent recipe drift")
					}
					errs <- e
				}(i)
			}
			wg.Wait()
			wall := time.Since(start)
			close(stop)
			peak := <-done
			runtime.ReadMemStats(&b)
			close(errs)
			for e := range errs {
				must(e)
			}
			t.Logf("concurrent actual four admissions stock=%v repetition=%d allocation=%d baselineRSS=%d peakRSS=%d baselineHeap=%d peakHeap=%d wall=%s", stock, rep, b.TotalAlloc-a.TotalAlloc, baseRSS, peak[0], a.HeapAlloc, peak[1], wall)
		}
	}
}
