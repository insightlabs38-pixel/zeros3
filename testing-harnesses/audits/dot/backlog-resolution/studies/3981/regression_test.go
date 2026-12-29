package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

// Exact completed-entry LRU from accepted2459, isolated reference.
type stockCache3981 struct {
	mu           sync.Mutex
	budget, used int64
	m            map[[32]byte]*authIdxEnt
	order        [][32]byte
}

func (c *stockCache3981) get(sha [32]byte, b []byte, p dwDcoreParams) (*dwDcoreIndex, error) {
	c.mu.Lock()
	e := c.m[sha]
	if e == nil {
		e = &authIdxEnt{}
		c.m[sha] = e
	} else if i := slices.Index(c.order, sha); i >= 0 {
		c.order = append(slices.Delete(c.order, i, i+1), sha)
	}
	c.mu.Unlock()
	e.once.Do(func() {
		x, err := dwDcoreBuildIndex([][]byte{b}, p)
		c.mu.Lock()
		defer c.mu.Unlock()
		e.x, e.err = x, err
		if err != nil {
			delete(c.m, sha)
			return
		}
		e.cost = int64(cap(x.table)+cap(x.bloom))*8 + int64(cap(b))
		if e.cost > c.budget {
			delete(c.m, sha)
			return
		}
		for c.used+e.cost > c.budget {
			old := c.order[0]
			c.order = c.order[1:]
			c.used -= c.m[old].cost
			delete(c.m, old)
		}
		c.order = append(c.order, sha)
		c.used += e.cost
	})
	return e.x, e.err
}
func TestBacklogNativePressureDetach3981(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("source"))
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	const size = 7987200
	var manifests []manifestV1
	var hashes [][32]byte
	for i, off := range []int{0, 1024 << 10, 2048 << 10} {
		b := raw[off : off+size]
		key := fmt.Sprintf("v%d", i)
		_, e := s.PutObject("source", key, b, "application/octet-stream", nil)
		must(e)
		_, m, e := s.HeadObject("source", key)
		must(e)
		manifests = append(manifests, m)
		hashes = append(hashes, sha256.Sum256(b))
	}
	p := dwDcoreLocalParams([]int{64})
	if p.Step == 0 {
		t.Fatal("step profile")
	}
	exact := func(x *dwDcoreIndex, b []byte, i int) [32]byte {
		at := (i*137111 + 1000) % (len(b) - 65536)
		target := bytes.Clone(b[at : at+65536])
		copy(target[32768:32784], b[:16])
		ops := x.MatchLocal(target, 64)
		h := sha256.New()
		var pos int64
		var head [32]byte
		for _, q := range ops {
			if q.TPos != pos || q.N <= 0 || pos+q.N > int64(len(target)) {
				t.Fatal("program")
			}
			binary.LittleEndian.PutUint64(head[:8], uint64(q.TPos))
			binary.LittleEndian.PutUint64(head[8:16], uint64(q.N))
			binary.LittleEndian.PutUint64(head[16:24], uint64(q.Base))
			binary.LittleEndian.PutUint64(head[24:], uint64(q.Off))
			h.Write(head[:])
			h.Write(q.Lit)
			if q.Base == 0 {
				if q.Off < 0 || q.Off+q.N > int64(len(b)) || !bytes.Equal(b[q.Off:q.Off+q.N], target[pos:pos+q.N]) {
					t.Fatal("copy proof")
				}
			} else if q.Base != -1 || !bytes.Equal(q.Lit, target[pos:pos+q.N]) {
				t.Fatal("literal proof")
			}
			pos += q.N
		}
		if pos != int64(len(target)) {
			t.Fatal("coverage")
		}
		var sum [32]byte
		copy(sum[:], h.Sum(nil))
		return sum
	}
	run := func(name string, budget int64, detached, expectDetach bool, manifests []manifestV1, hashes [][32]byte, p dwDcoreParams) [][32]byte {
		wc := newAuthWinCache(budget)
		m := &authMigrator{s: s, wc: wc}
		a := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
		b := &stockCache3981{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
		var results [][32]byte
		hits, miss := 0, 0
		start := time.Now()
		for i := 0; i < 18; i++ {
			k := i % len(manifests)
			data, _, e := m.load(manifests[k])
			must(e)
			if sha256.Sum256(data) != hashes[k] {
				t.Fatal("actual native materialization digest")
			}
			var x *dwDcoreIndex
			if detached {
				if a.m[hashes[k]] != nil {
					hits++
				} else {
					miss++
				}
				x, e = a.get(hashes[k], data, p)
			} else {
				if b.m[hashes[k]] != nil {
					hits++
				} else {
					miss++
				}
				x, e = b.get(hashes[k], data, p)
			}
			must(e)
			results = append(results, exact(x, data, i))
		}
		wall := time.Since(start).Nanoseconds()
		rows, charged := b.m, b.used
		if detached {
			rows, charged = a.m, a.used
		}
		if charged > authIdxCacheBytes {
			t.Fatal("charged budget")
		}
		var counted, tableBytes int64
		union := map[*byte]int{}
		detachedCount := 0
		for _, e := range wc.m {
			if len(e.data) > 0 {
				union[&e.data[0]] = cap(e.data)
			}
		}
		for _, e := range rows {
			cost := int64(cap(e.x.table)+cap(e.x.bloom)) * 8
			tableBytes += cost
			if len(e.x.bases) > 0 {
				data := e.x.bases[0]
				cost += int64(cap(data))
				union[&data[0]] = cap(data)
			} else {
				detachedCount++
			}
			if cost != e.cost {
				t.Fatal("exact backing charge", cost, e.cost)
			}
			counted += cost
		}
		if counted != charged {
			t.Fatal("charge")
		}
		var unionBytes int64
		for _, n := range union {
			unionBytes += int64(n)
		}
		if detached && expectDetach && detachedCount == 0 {
			t.Fatal("pressure not exercised")
		}
		t.Logf("actual native %s profileStep=%d sourceCache=%d detached=%t hits=%d misses=%d charged=%d retainedTables=%d unionSourceBacking=%d combinedBacking=%d detachedEntries=%d sourceHits=%d sourceMisses=%d sourceBytes=%d wallNS=%d", name, p.Step, budget, detached, hits, miss, charged, tableBytes, unionBytes, tableBytes+unionBytes, detachedCount, wc.hits.Load(), wc.misses.Load(), wc.bytes.Load(), wall)
		if detached && expectDetach {
			// A previous-issued full view remains valid while the cache detaches
			// entries. Concurrent rebinding returns distinct views, identical ops.
			k := -1
			for j, h := range hashes {
				if e := a.m[h]; e != nil && len(e.x.bases) == 0 {
					k = j
					break
				}
			}
			if k < 0 {
				t.Fatal("no detached entry")
			}
			data, _, e := m.load(manifests[k])
			must(e)
			bad := bytes.Clone(data)
			bad[0] ^= 1
			if x, e := a.get(hashes[k], bad, p); e == nil || x != nil {
				t.Fatal("wrong source binding")
			}
			x, e := a.get(hashes[k], data, p)
			must(e)
			want := exact(x, data, 0)
			var wg sync.WaitGroup
			errs := make(chan bool, 4)
			for j := 0; j < 4; j++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					y, e := a.get(hashes[k], data, p)
					if e != nil {
						errs <- true
						return
					}
					errs <- exact(y, data, 0) != want
				}()
			}
			wg.Wait()
			close(errs)
			for b := range errs {
				if b {
					t.Fatal("concurrent rebind")
				}
			}
			if exact(x, data, 0) != want {
				t.Fatal("issued view changed")
			}
		}
		return results
	}
	for _, budget := range []int64{authPlanWinCacheBytes, 16 << 20} {
		a := run("engine-window", budget, false, true, manifests, hashes, p)
		b := run("engine-window", budget, true, true, manifests, hashes, p)
		if !slices.Equal(a, b) {
			t.Fatal("native exact stock program parity")
		}
	}
	// Independent actual small SQLite source history, pressure-free stepped
	// and dense stock path; retain semantic and low-pressure controls.
	var sql struct{ Files []struct{ File, SHA string } }
	receipt, e := os.ReadFile("/tmp/zs-resume/studies/3932/out/result.json")
	must(e)
	must(json.Unmarshal(receipt, &sql))
	var smallMan []manifestV1
	var smallSHA [][32]byte
	for i, v := range sql.Files {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS3981_SQLITE"), v.File))
		must(e)
		h := sha256.Sum256(b)
		if fmt.Sprintf("%x", h) != v.SHA {
			t.Fatal("actual sqlite source")
		}
		key := fmt.Sprintf("sql%d", i)
		_, e = s.PutObject("source", key, b, "application/octet-stream", nil)
		must(e)
		_, m, e := s.HeadObject("source", key)
		must(e)
		smallMan = append(smallMan, m)
		smallSHA = append(smallSHA, h)
	}
	for _, sp := range []dwDcoreParams{p, dwDcoreDefaultParams()} {
		a := run("sqlite-history", authPlanWinCacheBytes, false, false, smallMan, smallSHA, sp)
		b := run("sqlite-history", authPlanWinCacheBytes, true, false, smallMan, smallSHA, sp)
		if !slices.Equal(a, b) {
			t.Fatal("small stock program parity")
		}
	}
	// Hold a decoded input and native returned index across real pressure.
	cache := &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}
	src := bytes.Clone(raw[:size])
	bad := bytes.Clone(src)
	bad[0] ^= 1
	if x, e := cache.get(hashes[0], bad, p); e == nil || x != nil || len(cache.m) != 0 {
		t.Fatal("unverified initial source retained")
	}

	old, e := cache.get(hashes[0], src, p)
	must(e)
	want := exact(old, src, 0)
	for j, off := range []int{1024 << 10, 2048 << 10} {
		_, e := cache.get(hashes[j+1], bytes.Clone(raw[off:off+size]), p)
		must(e)
	}
	if exact(old, src, 0) != want {
		t.Fatal("retained old index mutated")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
}
