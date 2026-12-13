package main

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

func TestMA2768BoundaryRepresentation(t *testing.T) {
	for _, n := range []int{1024, 4096, 16384, 65536} {
		stride := uint32(5)
		dense := make([]uint32, n+1)
		for i := 1; i <= n; i++ {
			dense[i] = dense[i-1] + uint32(i%13)*stride
		}
		if x := ma2768PackBounds(dense); x != nil {
			t.Fatal("must keep dense on wide block", n)
		}
		stride = 1
		for i := 1; i <= n; i++ {
			dense[i] = dense[i-1] + uint32(i%13)*stride
		}
		x := ma2768PackBounds(dense)
		if len(x) != n/16 {
			t.Fatal("missed ordinary compact representation", n)
		}
		r := &locRun{ma2768Blocks: x}
		for b := range n {
			a, z := r.ma2768Bounds(uint32(b))
			if a != dense[b] || z != dense[b+1] {
				t.Fatal("incorrect exact compact span", n, b)
			}
		}
	}
}

func TestMA2768NativeLocatorProbes(t *testing.T) {
	dir := os.Getenv("MA2768_FIXTURE")
	if dir == "" {
		t.Skip("paired persisted native locator fixture only")
	}
	n, e := strconv.Atoi(os.Getenv("MA2768_RECORDS"))
	mustOK(t, e)
	if n < 32768 {
		t.Fatal("too small for intended run coverage", n)
	}
	var openA, openB runtime.MemStats
	runtime.ReadMemStats(&openA)
	c, t0 := df61CPU(), time.Now()
	s, e := OpenStoreShared(dir)
	mustOK(t, e)
	defer s.Close()
	openCPU, open := df61CPU()-c, time.Since(t0)
	runtime.ReadMemStats(&openB)
	st := s.packSnap()
	before := s.LocatorStats()
	if before.Runs < 1 || before.RunRows < n/2 {
		t.Fatal("expected persisted native coverage", before.Runs, before.RunRows, n)
	}
	runs := 0
	for _, x := range st.levels {
		if x.run != nil && x.run.run.ma2768Blocks != nil {
			runs++
		}
	}
	if ma2768CompactBoundaries && runs == 0 {
		t.Fatal("no locator eligible for compact bounds")
	}
	if !ma2768CompactBoundaries && runs != 0 {
		t.Fatal("stock opened with compact bounds")
	}
	batch := make([]*locRec, 64)
	const m = 65536
	for _, mix := range []int{0, 30, 100} {
		rng := rand.New(rand.NewSource(int64(276880 + mix)))
		probes := make([][32]byte, m)
		want := make([]bool, m)
		for i := range probes {
			if rng.Intn(100) < mix {
				probes[i] = sha256.Sum256(df63Body(rng.Intn(n), 64))
				want[i] = true
			} else {
				rng.Read(probes[i][:])
			}
		}
		single := make([]*locRec, m)
		rows0 := s.LocatorStats().RowsRead
		c, t0 := df61CPU(), time.Now()
		for i := range probes {
			single[i] = st.best(&probes[i])
		}
		sc, sw := df61CPU()-c, time.Since(t0)
		rows1 := s.LocatorStats().RowsRead
		all := make([]*locRec, m)
		c, t0 = df61CPU(), time.Now()
		for i := 0; i < m; i += 64 {
			st.bestMany(probes[i:i+64], batch)
			copy(all[i:i+64], batch)
		}
		bc, bw := df61CPU()-c, time.Since(t0)
		rows2 := s.LocatorStats().RowsRead
		h := sha256.New()
		got := 0
		for i, k := range probes {
			h.Write(k[:])
			a, z := single[i], all[i]
			if (a != nil) != want[i] || (z != nil) != want[i] {
				t.Fatal("lookup mismatch", i, want[i], a != nil, z != nil)
			}
			if a != nil {
				if a.sum != k || *a != *z {
					t.Fatal("descriptor mismatch", i)
				}
				h.Write(binary.LittleEndian.AppendUint32(nil, a.pack))
				h.Write(binary.LittleEndian.AppendUint64(nil, a.off()))
				got++
			}
		}
		t.Logf("MA2768 shape=%s arm=%s pair=%s hit=%d found=%d runs=%d packed_runs=%d records=%d disk=%d resident=%d single_rows=%d batch_rows=%d open_ns=%d open_cpu_ns=%d open_alloc=%d single_ns=%d single_cpu_ns=%d batch_ns=%d batch_cpu_ns=%d sha256=%x",
			os.Getenv("MA2768_SHAPE"), os.Getenv("MA2768_LAYOUT"), os.Getenv("MA2768_PAIR"), mix, got, before.Runs, runs, before.RunRows, before.RunFileBytes, before.RunResidentByte,
			rows1-rows0, rows2-rows1, open.Nanoseconds(), openCPU.Nanoseconds(), openB.TotalAlloc-openA.TotalAlloc, sw.Nanoseconds(), sc.Nanoseconds(), bw.Nanoseconds(), bc.Nanoseconds(), h.Sum(nil))
	}
}
