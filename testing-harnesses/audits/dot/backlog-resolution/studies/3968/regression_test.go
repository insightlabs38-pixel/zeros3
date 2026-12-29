package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeDetachedAnchorReference3968(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type origin struct {
		path   string
		off, n int64
		sha    [32]byte
	}
	read := func(o origin) []byte {
		f, e := os.Open(o.path)
		must(e)
		defer f.Close()
		b := make([]byte, o.n)
		n, e := f.ReadAt(b, o.off)
		must(e)
		if n != len(b) {
			t.Fatal("short")
		}
		return b
	}
	var engine []origin
	for _, off := range []int64{0, 1024 << 10, 2048 << 10} {
		o := origin{path: "/tmp/zs-base235/zeros3.go", off: off, n: 7987200}
		o.sha = sha256.Sum256(read(o))
		engine = append(engine, o)
	}
	var source struct {
		Files []struct {
			File, SHA string
			Size      int64
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3932/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &source))
	var sqlite []origin
	if os.Getenv("ZS3968_SQLITE") == "" {
		t.Fatal("producer input required")
	}
	for _, x := range source.Files {
		o := origin{path: os.Getenv("ZS3968_SQLITE") + "/" + x.File, n: x.Size}
		o.sha = sha256.Sum256(read(o))
		if fmt.Sprintf("%x", o.sha) != x.SHA {
			t.Fatal("actual SQLite receipt")
		}
		sqlite = append(sqlite, o)
	}
	type key struct {
		sha [32]byte
		p   dwDcoreParams
	}
	type ent struct {
		x    *dwDcoreIndex
		cost int64
	}
	trace := func(name string, src []origin, p dwDcoreParams, detach bool) (digests [][32]byte) {
		runtime.GC()
		var base runtime.MemStats
		runtime.ReadMemStats(&base)
		m := map[key]ent{}
		var order []key
		var used, peak, readBytes, buildNS, verifyNS int64
		hits, miss := 0, 0
		start := time.Now()
		for turn := 0; turn < 18; turn++ {
			o := src[turn%len(src)]
			b := read(o)
			readBytes += int64(len(b))
			stamp := time.Now()
			if sha256.Sum256(b) != o.sha {
				t.Fatal("source verification")
			}
			verifyNS += time.Since(stamp).Nanoseconds()
			k := key{o.sha, p}
			v, ok := m[k]
			if ok {
				hits++
				i := slices.Index(order, k)
				if i < 0 {
					t.Fatal("order")
				}
				order = append(slices.Delete(order, i, i+1), k)
			} else {
				miss++
				stamp = time.Now()
				x, e := dwDcoreBuildIndex([][]byte{b}, p)
				must(e)
				buildNS += time.Since(stamp).Nanoseconds()
				cost := int64(cap(x.table))*8 + int64(cap(x.bloom))*8 + int64(cap(x.starts))*8
				if detach {
					x.bases = nil
				} else {
					cost += int64(cap(b))
				}
				v = ent{x, cost}
				if cost <= authIdxCacheBytes {
					for used+cost > authIdxCacheBytes {
						old := order[0]
						order = order[1:]
						used -= m[old].cost
						delete(m, old)
					}
					order = append(order, k)
					m[k] = v
					used += cost
					peak = max(peak, used)
				}
			}
			x := *v.x
			if detach {
				x.bases = [][]byte{b}
			}
			// Genuine adjacent source region, plus a short deterministic actual source
			// splice so this is a COPY/ADD workload, not identical-input shortcut.
			at := (turn*137111 + 1000) % (len(b) - 65536)
			target := append([]byte{}, b[at:at+65536]...)
			copy(target[32768:32784], b[0:16])
			ops := x.MatchLocal(target, 64)
			h := sha256.New()
			var header [32]byte
			var pos int64
			for _, q := range ops {
				if q.TPos != pos || q.N <= 0 || q.N > int64(len(target))-pos {
					t.Fatal("program geometry")
				}
				binary.LittleEndian.PutUint64(header[0:8], uint64(q.TPos))
				binary.LittleEndian.PutUint64(header[8:16], uint64(q.N))
				binary.LittleEndian.PutUint64(header[16:24], uint64(q.Base))
				binary.LittleEndian.PutUint64(header[24:32], uint64(q.Off))
				h.Write(header[:])
				h.Write(q.Lit)
				if q.Base == 0 {
					if q.Off < 0 || q.Off+q.N > int64(len(b)) || string(b[q.Off:q.Off+q.N]) != string(target[pos:pos+q.N]) {
						t.Fatal("COPY exact")
					}
				} else if q.Base != -1 || int64(len(q.Lit)) != q.N || string(q.Lit) != string(target[pos:pos+q.N]) {
					t.Fatal("ADD exact")
				}
				pos += q.N
			}
			if pos != int64(len(target)) {
				t.Fatal("coverage")
			}
			var d [32]byte
			copy(d[:], h.Sum(nil))
			digests = append(digests, d)
		}
		wall := time.Since(start).Nanoseconds()
		runtime.GC()
		var end runtime.MemStats
		runtime.ReadMemStats(&end)
		runtime.KeepAlive(m)
		t.Logf("actual %s detached=%t hits=%d misses=%d retainedBacking=%d peakCharged=%d heapAfterGCdelta=%d sourceRead=%d verificationNS=%d indexBuildNS=%d wallNS=%d", name, detach, hits, miss, used, peak, int64(end.HeapAlloc)-int64(base.HeapAlloc), readBytes, verifyNS, buildNS, wall)
		return
	}
	for _, c := range []struct {
		name string
		src  []origin
	}{{"engine-overlapping-windows", engine}, {"actual-sqlite-history", sqlite}} {
		for _, p := range []dwDcoreParams{dwDcoreDefaultParams(), dwDcoreLocalParams([]int{64})} {
			name := fmt.Sprintf("%s-step%d", c.name, p.Step)
			a := trace(name, c.src, p, false)
			b := trace(name, c.src, p, true)
			if !slices.Equal(a, b) {
				t.Fatal("exact program identity", name)
			}
		}
	}

}
