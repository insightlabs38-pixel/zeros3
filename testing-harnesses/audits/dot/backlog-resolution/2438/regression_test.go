package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

var matchSink2438 []dwDcoreOp

func TestBacklogLazyAnchorOccupancy2438(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" || fmt.Sprintf("%x", sha256.Sum256(elf)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("owner")
	}
	changed := func(p []byte) []byte {
		q := bytes.Clone(p)
		for i := 4096; i < len(q); i += 4096 {
			q[i] ^= 1
		}
		return q
	}
	fixtures := []struct {
		name   string
		bas    [][]byte
		target []byte
	}{
		{"source-near", [][]byte{raw[:1<<20]}, changed(raw[:1<<20])},
		{"source-rebase", [][]byte{raw[2<<20 : 3<<20]}, changed(raw[:1<<20])},
		{"elf-near", [][]byte{elf[:1<<20]}, changed(elf[:1<<20])},
		{"unrelated", [][]byte{raw[:1<<20]}, elf[:1<<20]},
		{"multi-cross", [][]byte{raw[:350000], elf[100000:450000], nil, raw[2<<20 : (2<<20)+350000]}, append(bytes.Clone(raw[2<<20:(2<<20)+210000]), elf[120000:340000]...)},
		{"small", [][]byte{raw[:256<<10]}, elf[:256<<10]},
		{"two-mib-rebase", [][]byte{raw[2<<20 : 4<<20]}, changed(raw[:2<<20])},
		{"early-near-late-unrelated", [][]byte{raw[:2<<20]}, append(changed(raw[:1<<20]), elf[1<<20:2<<20]...)},
	}
	for _, f := range fixtures {
		x, e := dwDcoreBuildIndex(f.bas, dwDcoreDefaultParams())
		must(e)
		for _, loc := range []int{0, 32} {
			stock := x.stockMatchLocal2438(f.target, loc)
			candidate := x.MatchLocal(f.target, loc)
			if !reflect.DeepEqual(stock, candidate) {
				t.Fatal("exact native program", f.name, loc)
			}
			var out []byte
			for _, o := range candidate {
				if o.TPos != int64(len(out)) {
					t.Fatal("position")
				}
				if o.Base < 0 {
					out = append(out, o.Lit...)
				} else {
					out = append(out, f.bas[o.Base][o.Off:o.Off+o.N]...)
				}
			}
			if !bytes.Equal(out, f.target) {
				t.Fatal("exact decoded original")
			}
			// Complete match timing includes lazy construction. No eager bitmap or shared retained index allocation.
			for rep := range 4 {
				for j := range 2 {
					arm := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					if arm == 0 {
						matchSink2438 = x.stockMatchLocal2438(f.target, loc)
					} else {
						matchSink2438 = x.MatchLocal(f.target, loc)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					if !reflect.DeepEqual(matchSink2438, stock) {
						t.Fatal("timed exact")
					}
					t.Logf("input=%s loc=%d table=%d arm=%d rep=%d alloc=%d wall=%s", f.name, loc, len(x.table), arm, rep, b.TotalAlloc-a.TotalAlloc, elapsed)
				}
			}
		}
		// Native stepped path is literally the same untouched function.
		p := dwDcoreDefaultParams()
		p.Step = 16
		step, e := dwDcoreBuildIndex(f.bas, p)
		must(e)
		if !reflect.DeepEqual(step.MatchLocal(f.target, 32), step.stockMatchLocal2438(f.target, 32)) {
			t.Fatal("stepped exact")
		}
	}
}
