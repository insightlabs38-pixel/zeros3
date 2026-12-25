package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type statRepeat969 struct {
	b   []byte
	off int
}

func (r *statRepeat969) Read(p []byte) (int, error) {
	n := 0
	for len(p) > 0 {
		k := copy(p, r.b[r.off:])
		n += k
		p = p[k:]
		r.off = (r.off + k) % len(r.b)
	}
	return n, nil
}

type statRoot969 struct {
	b, k string
	size int64
	m    *reachManifest
}
type statResult969 struct {
	objects, logical, refs, refbytes, unique, shared, exclusive, uniquen int64
	keys                                                                 map[[32]byte][2]int64
}

func statScope969(roots []statRoot969, sel statsScope, reuse bool) (statResult969, int64) {
	var res statResult969
	tbl := newDigestTable(1024)
	var flags []uint8
	seen := map[listRef]uint8{}
	var visits int64
	for _, r := range roots {
		if r.m == nil {
			panic("nonhealthy reference")
		}
		m := r.m
		in := sel.matches(r.b, r.k)
		flag := uint8(2)
		if in {
			flag = 1
			res.objects++
			res.logical += r.size
		}
		start, prev := 0, int64(0)
		if reuse && m.tree.n > 0 && m.tree.rows > 0 && m.tree.rows <= int64(len(m.ends)) && m.ends[m.tree.rows-1] == m.tree.bytes {
			if seen[m.tree]&flag != 0 {
				start = int(m.tree.rows)
				prev = m.tree.bytes
				if in {
					res.refs += m.tree.rows
					res.refbytes += m.tree.bytes
				}
			} else {
				seen[m.tree] |= flag
			}
		}
		for i := start; i < len(m.ends); i++ {
			n := m.ends[i] - prev
			prev = m.ends[i]
			visits++
			idx, new := tbl.add([32]byte(m.sums[i*32:i*32+32]), n)
			if new {
				flags = append(flags, 0)
			}
			flags[idx] |= flag
			if in {
				res.refs++
				res.refbytes += n
			}
		}
	}
	res.keys = make(map[[32]byte][2]int64, len(tbl.keys))
	for i, fl := range flags {
		n := tbl.lens[i]
		res.keys[tbl.keys[i]] = [2]int64{n, int64(fl)}
		if fl&1 == 0 {
			continue
		}
		res.unique += n
		res.uniquen++
		if fl&2 != 0 {
			res.shared += n
		} else {
			res.exclusive += n
		}
	}
	return res, visits
}
func statCPU969() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestBacklogStatsTree969(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_969_ROOT")
	for _, family := range []string{"A", "B"} {
		t.Run(family, func(t *testing.T) {
			path := filepath.Join(root, "ext94", "tree"+family, "bin/zeros3")
			raw, e := os.ReadFile(path)
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModeOff)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			const size int64 = 132 << 20
			for i := 0; i < 2; i++ {
				src := raw
				if i == 1 {
					src = bytes.Clone(raw)
					for j := 0; j < 256; j++ {
						src[(j*7919)%len(src)] ^= 1
					}
				}
				h := sha256.New()
				if _, e = io.Copy(h, io.LimitReader(&statRepeat969{b: src}, size)); e != nil {
					t.Fatal(e)
				}
				done := s.beginOp()
				ing, e := s.ingestStream(io.LimitReader(&statRepeat969{b: src}, size), true, ingestOptions{size: size, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprintf("source/%d", i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				_, m, e := s.headServed("b", fmt.Sprintf("source/%d", i))
				if e != nil || m.list == nil {
					t.Fatal("source not paged", e)
				}
				for j := 0; j < 24; j++ {
					dst := fmt.Sprintf("%s/%d/%02d", []string{"inside", "outside"}[j%2], i, j)
					_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: fmt.Sprintf("source/%d", i), DstBucket: "b", DstKey: dst})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			// Native structural verification and representative whole-body hashes;
			// the test only prices the statistics accumulator, not deep hashing.
			vr, e := s.Verify(false)
			if e != nil || !vr.OK() {
				t.Fatal("native verify", e, vr.Issues)
			}
			for i := 0; i < 2; i++ {
				src := raw
				if i == 1 {
					src = bytes.Clone(raw)
					for j := 0; j < 256; j++ {
						src[(j*7919)%len(src)] ^= 1
					}
				}
				h := sha256.New()
				if _, e = io.Copy(h, io.LimitReader(&statRepeat969{b: src}, size)); e != nil {
					t.Fatal(e)
				}
				_, m, e := s.headServed("b", fmt.Sprintf("source/%d", i))
				if e != nil {
					t.Fatal(e)
				}
				if m.man.ObjectSHA256 != fmt.Sprintf("%x", h.Sum(nil)) || m.man.TotalLength != size {
					t.Fatal("native original whole identity", i)
				}
				got, e := s.readServedRange(m, 0, min(size, 4096))
				if e != nil || !bytes.Equal(got, src[:4096]) {
					t.Fatal("native range", e)
				}
			}
			var roots []statRoot969
			_, e = s.reachabilityScanOpts(reachOpts{dependencies: true, cur: func(b, k string, n int64, m *reachManifest, why string) {
				if m == nil {
					t.Fatalf("root %s: %s", k, why)
				}
				roots = append(roots, statRoot969{b, k, n, m})
			}})
			if e != nil || len(roots) != 50 {
				t.Fatal("root census", len(roots), e)
			}
			// Explicit complete verified tree-prefix equivalence, independently of
			// identity used by reference accumulator, across actual native manifests.
			seen := map[listRef]*reachManifest{}
			treeRoots := 0
			for _, r := range roots {
				m := r.m
				if m.tree.n == 0 {
					continue
				}
				treeRoots++
				n := int(m.tree.rows)
				if n <= 0 || n > len(m.ends) {
					t.Fatal("native tree geometry")
				}
				if p := seen[m.tree]; p != nil {
					if !bytes.Equal(p.sums[:n*32], m.sums[:n*32]) || !reflect.DeepEqual(p.ends[:n], m.ends[:n]) {
						t.Fatal("tree prefix mismatch")
					}
				} else {
					seen[m.tree] = m
				}
			}
			if treeRoots < 2 {
				t.Fatal("no native paged list reuse")
			}
			t.Logf("stat969 family=%s roots=%d paged=%d distinct=%d", family, len(roots), treeRoots, len(seen))
			for _, sel := range []statsScope{{}, {bucket: "b", prefix: "inside/"}, {bucket: "b", key: "source/0"}} {
				stock, e := s.computeStats(sel)
				if e != nil {
					t.Fatal(e)
				}
				want, n0 := statScope969(roots, sel, false)
				if want.objects != int64(stock.CurrentObjectCount) || want.logical != stock.LogicalCurrentBytes || want.refs != int64(stock.LogicalChunkReferenceCount) || want.refbytes != stock.LogicalChunkReferenceBytes || want.unique != stock.ScopeUniqueChunkBytes || want.shared != stock.ScopeSharedChunkBytes || want.exclusive != stock.ScopeExclusiveChunkBytes || want.uniquen != int64(stock.ScopeUniqueChunkCount) {
					t.Fatal("native report mismatch", stock, want)
				}
				for trial := 0; trial < 8; trial++ {
					for k := 0; k < 2; k++ {
						alt := (trial+k)%2 == 1
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu := statCPU969()
						at := time.Now()
						got, n := statScope969(roots, sel, alt)
						wall := time.Since(at)
						cpu = statCPU969() - cpu
						runtime.ReadMemStats(&b)
						if !reflect.DeepEqual(got, want) {
							t.Fatal("exact accumulator flags/counts")
						}
						t.Logf("stat969 scope=%q/%q/%q trial=%d alt=%t rows=%d stockrows=%d cpu_ns=%d wall=%s alloc=%d", sel.bucket, sel.prefix, sel.key, trial, alt, n, n0, cpu, wall, b.TotalAlloc-a.TotalAlloc)
					}
				}
			}
		})
	}
}
