package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu1003() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func physical1003(root string) (int64, error) {
	var n int64
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return nil
		}
		n += st.Blocks * 512
		return nil
	})
	return n, e
}
func TestBacklogMTGroup1003(t *testing.T) {
	const size = 128 << 20
	m := new([srcMTWords]uint32)
	m[0] = 5489
	for i := 1; i < srcMTWords; i++ {
		v := m[i-1]
		m[i] = 1812433253*(v^(v>>30)) + uint32(i)
	}
	g := srcSeg{kind: srcRandom, gen: srcMT19937, out: srcRaw, n: size, mt: m, mtPos: srcMTWords}
	recipe := srcRecipe{segs: []srcSeg{g}, size: size}
	var parts [][]byte
	if e := recipe.checkpoints(func() error { return nil }, func(b []byte) error { parts = append(parts, bytes.Clone(b)); return nil }); e != nil {
		t.Fatal(e)
	}
	var states []byte
	for _, p := range parts {
		states = append(states, p...)
	}
	nStates := len(states) / srcMTState
	memory := func(first int, k int64, st *[srcMTWords]uint32) error {
		return srcLoadState(parts[first+int(k/srcMTPerPart)], k%srcMTPerPart, st)
	}
	// Exact complete original logical source SHA by bounded streaming and native owner states.
	h := sha256.New()
	buf := make([]byte, 1<<20)
	for off := int64(0); off < size; off += int64(len(buf)) {
		if e := g.read(buf, off, memory); e != nil {
			t.Fatal(e)
		}
		h.Write(buf)
	}
	t.Logf("mtgroup1003 states=%d original_bytes=%d original_sha=%x", nStates, size, h.Sum(nil))
	rng := rand.New(rand.NewSource(1003))
	offsets := make([]int64, 256)
	for i := range offsets {
		offsets[i] = rng.Int63n(size - 65536)
	}
	expected := map[int][][]byte{}
	for _, sz := range []int{4096, 65536} {
		for _, off := range offsets {
			b := make([]byte, sz)
			if e := g.read(b, off, memory); e != nil {
				t.Fatal(e)
			}
			expected[sz] = append(expected[sz], b)
		}
	}
	for _, group := range []int{1, 4, 16, 64} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		base, e := physical1003(dir)
		if e != nil {
			t.Fatal(e)
		}
		var ids [][32]byte
		var lengths []int
		sink := s.newComponentSink()
		for pos := 0; pos < nStates; pos += group {
			p := states[pos*srcMTState : min(pos+group, nStates)*srcMTState]
			id := sha256.Sum256(p)
			if e = sink.add(id, p); e != nil {
				t.Fatal(e)
			}
			ids = append(ids, id)
			lengths = append(lengths, len(p))
		}
		if e = sink.Flush(); e != nil {
			t.Fatal(e)
		}
		sink.Abort()
		final, e := physical1003(dir)
		if e != nil {
			t.Fatal(e)
		}
		var priced, stored int64
		located := 0
		for i, id := range ids {
			p, e := s.casRead(id)
			if e != nil || len(p) != lengths[i] || sha256.Sum256(p) != id {
				t.Fatal("native component", e)
			}
			if loc, ok := s.packLookup(id); ok {
				stored += int64(loc.stored)
				priced += int64(loc.stored) + packRecordBytes
				located++
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		closedBytes, e := physical1003(dir)
		if e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("mtgroup1003 group=%d parts=%d located=%d raw=%d located_stored=%d native_record_price=%d allocated_delta=%d after_close_delta=%d", group, len(ids), located, len(states), stored, priced, final-base, closedBytes-base)
		for _, sz := range []int{4096, 65536} {
			for trial := 0; trial < 3; trial++ {
				runtime.GC()
				var ma, mb runtime.MemStats
				runtime.ReadMemStats(&ma)
				cpu, at := cpu1003(), time.Now()
				var reads, bytesRead int64
				dst := make([]byte, sz)
				digest := sha256.New()
				for ri, off := range offsets {
					last := -1
					var part []byte
					local := func(_ int, k int64, st *[srcMTWords]uint32) error {
						idx := int(k) / group
						if idx != last {
							p, e := s.casRead(ids[idx])
							if e != nil {
								return e
							}
							part, last = p, idx
							reads++
							bytesRead += int64(len(p))
						}
						return srcLoadState(part, k%int64(group), st)
					}
					if e := g.read(dst, off, local); e != nil {
						t.Fatal(e)
					}
					if !bytes.Equal(dst, expected[sz][ri]) {
						t.Fatal("exact selected bytes", group, off)
					}
					digest.Write(dst)
				}
				c, w := cpu1003()-cpu, time.Since(at)
				runtime.ReadMemStats(&mb)
				t.Logf("mtgroup1003 query group=%d size=%d trial=%d reads=%d component_bytes=%d cpu_ns=%d wall_ns=%d alloc=%d hash=%x", group, sz, trial, reads, bytesRead, c, w.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc, digest.Sum(nil))
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
