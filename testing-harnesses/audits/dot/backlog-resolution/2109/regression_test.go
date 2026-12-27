package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestBacklogXDDeferredSingleton2109(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	old, e := os.ReadFile("/tmp/zs-base215/zeros3.go")
	must(e)
	base := old[1<<20 : (1<<20)+(256<<10)]
	baseSHA := sha256.Sum256(base)
	// Actual native LZRC encoding of exact real source-derived literal programs
	// and a real native source copy. Distinct dictionary/raw modes control eligibility.
	modes := []byte{xdModeLZRC, xdModeDict | xdModeLZRC, 0, xdModeLZRC, xdModeLZRC}
	span := 64 << 10
	var target []byte
	var payloads [][]byte
	for i, mode := range modes {
		off := i * 4096
		lit := src[(2<<20)+i*span : (2<<20)+i*span+span-4096]
		prog := []byte{1, 0}
		prog = binary.AppendUvarint(prog, uint64(off))
		prog = binary.AppendUvarint(prog, 4096)
		prog = append(prog, 0)
		prog = binary.AppendUvarint(prog, uint64(len(lit)))
		prog = append(prog, lit...)
		target = append(target, base[off:off+4096]...)
		target = append(target, lit...)
		pay := prog
		if mode&xdModeLZRC != 0 {
			var dict, desc []byte
			if mode&xdModeDict != 0 {
				dict = base[:8192]
				desc = []byte{1, 0, 0}
				desc = binary.AppendUvarint(desc, uint64(len(dict)))
			}
			pay = xdLZRCPayload(prog, dict, len(prog)+1024)
			if pay == nil {
				t.Fatal("native LZRC did not encode actual source", i)
			}
			pay = append(desc, pay...)
		}
		payloads = append(payloads, pay)
	}
	sum := sha256.Sum256(target)
	header := append([]byte(xdMagic), xdVersionLZRC)
	header = binary.AppendUvarint(header, uint64(len(target)))
	header = append(header, sum[:]...)
	header = append(header, 1)
	header = append(header, baseSHA[:]...)
	header = binary.AppendUvarint(header, uint64(len(base)))
	header = binary.AppendUvarint(header, uint64(len(modes)))
	for i, mode := range modes {
		header = binary.AppendUvarint(header, uint64(span))
		header = append(header, mode)
		header = binary.AppendUvarint(header, uint64(len(payloads[i])))
	}
	blob := bytes.Clone(header)
	for _, x := range payloads {
		blob = append(blob, x...)
	}
	hdr, more, e := xdParseHeader(blob)
	must(e)
	if more || hdr.total != int64(len(blob)) || len(hdr.frames) != 5 {
		t.Fatal("actual native header")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	stage := func(parts ...[]byte) []authPiece {
		w := s.newAuthPieceWriter()
		for _, b := range parts {
			w.align(-1)
			n, e := w.Write(b)
			must(e)
			if n != len(b) {
				t.Fatal("staged short piece")
			}
		}
		ps, e := w.finish()
		must(e)
		return ps
	}
	prs := stage(append([][]byte{header}, payloads...)...)
	bps := stage(base)
	rec := &authRecord{SHA: sum, Size: int64(len(target)), Form: authFormDelta, Depth: 1, Bases: hdr.bases, Pieces: prs}
	br := &authRecord{SHA: baseSHA, Size: int64(len(base)), Form: authFormPin, Pieces: bps}
	newBody := func(pc *xdProgCache) *authDeltaBody {
		c := s.newAuthScanCtx()
		c.pc = pc
		c.cc = nil
		c.pieceCap = authScanPieceBytes
		return &authDeltaBody{c: c, rec: rec, hdr: hdr, blob: newPieceSeq(c, prs), frames: map[int]*xdProg{}, pf: []int{0, 3, 4}, bases: []authBody{&authPinBody{c: c, rec: br}}}
	}
	for _, mode := range []struct {
		name           string
		lo, hi         int
		stockReads     int64
		candidateReads int64
	}{{"singleton", 0, 0, 1, 0}, {"mixed-singleton", 0, 2, 1, 0}, {"no-eligible", 1, 2, 0, 0}, {"two", 3, 4, 2, 2}, {"all", 0, 4, 3, 3}} {
		for _, candidate := range []bool{false, true} {
			d := newBody(nil)
			if candidate {
				d.prefetchFrames(mode.lo, mode.hi)
			} else {
				d.stockPrefetchFrames2109(mode.lo, mode.hi)
			}
			got := d.c.st.pieceReads.Load()
			want := mode.stockReads
			if candidate {
				want = mode.candidateReads
			}
			if got != want {
				t.Fatalf("%s candidate=%t piece reads=%d want=%d", mode.name, candidate, got, want)
			}
			b := make([]byte, (mode.hi-mode.lo+1)*span)
			var n int
			var e error
			if candidate {
				n, e = d.ReadAt(b, int64(mode.lo*span))
			} else {
				n, e = d.stockReadAt2109(b, int64(mode.lo*span))
			}
			must(e)
			if n != len(b) || !bytes.Equal(b, target[mode.lo*span:(mode.hi+1)*span]) {
				t.Fatal("exact native read", mode.name)
			}
			t.Logf("actual %s candidate=%t speculative CAS reads=%d full piece reads=%d decoded=%d dicts=%d", mode.name, candidate, got, d.c.st.pieceReads.Load(), d.c.st.progs.Load(), d.c.st.dicts.Load())
			d.c.close()
		}
	}
	// Paired complete ordinary stock/candidate single-frame calls (not merely prefetch).
	for pair := 0; pair < 5; pair++ {
		for arm := 0; arm < 2; arm++ {
			candidate := (pair+arm)%2 != 0
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			t0 := time.Now()
			for range 30 {
				d := newBody(nil)
				b := make([]byte, 4096)
				var n int
				var e error
				if candidate {
					n, e = d.ReadAt(b, 16384)
				} else {
					n, e = d.stockReadAt2109(b, 16384)
				}
				must(e)
				if n != len(b) || !bytes.Equal(b, target[16384:20480]) {
					t.Fatal("range")
				}
				d.c.close()
			}
			runtime.ReadMemStats(&m1)
			t.Logf("actual singleton pair=%d candidate=%t wall=%d alloc=%d payload=%d", pair, candidate, time.Since(t0).Nanoseconds(), m1.TotalAlloc-m0.TotalAlloc, hdr.frames[0].plen)
		}
	}
	// Actual shared native program cache and concurrent independent readers,
	// including dictionary-dependent frames, full bytes and cache admissions.
	for _, candidate := range []bool{false, true} {
		pc := newXDProgCache(8 << 20)
		var wg sync.WaitGroup
		errs := make(chan error, 6)
		for range 6 {
			wg.Go(func() {
				d := newBody(pc)
				defer d.c.close()
				b := make([]byte, len(target))
				var n int
				var e error
				if candidate {
					n, e = d.ReadAt(b, 0)
				} else {
					n, e = d.stockReadAt2109(b, 0)
				}
				if e != nil || n != len(b) || !bytes.Equal(b, target) {
					errs <- fmt.Errorf("concurrent whole %d: %v", n, e)
				}
			})
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Error(e)
		}
		t.Logf("actual shared cache candidate=%t stats=%+v", candidate, pc.stats())
	}
	// Each staged component and actual whole original hash are retained in the receipt.
	t.Logf("actual source slices owner=%x base=%x target=%x frames=%d envelope=%d pieces=%d source=%s", sha256.Sum256(src), sha256.Sum256(old), sum, len(modes), len(blob), len(prs), filepath.Base("/tmp/zs-base219/zeros3.go"))
}
