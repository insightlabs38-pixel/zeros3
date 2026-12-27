package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeSpoolSmallHoldout2291(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	for _, n := range []int{2000, 40000, 160000, 300000} {
		// Prepare deterministic actual source-projected encoded rows once outside
		// both timed arms; compare writer only, not a recipient or merge ingress.
		keys := make([][]byte, 0, n*2)
		vals := make([][]byte, 0, n*2)
		for i := 0; i < n; i++ {
			keys = append(keys, []byte(fmt.Sprintf("i%08d", i)))
			vals = append(vals, binary.AppendUvarint(nil, uint64(i)))
		}
		for i := 0; i < n; i++ {
			keys = append(keys, []byte(fmt.Sprintf("k%08d", i)))
			v := stateLatest{off: int64(i), time: int64(i), val: lines[i%len(lines)]}
			vals = append(vals, v.encode())
		}
		var old stateRun
		for rep := 0; rep < 3; rep++ {
			for j := 0; j < 2; j++ {
				arm := (rep + j) % 2
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				start := time.Now()
				var w *stateRunWriter
				if arm == 0 {
					w = newStateRunWriter()
				} else {
					w = newAdaptiveStateRunWriter(16 << 20)
				}
				for i, k := range keys {
					must(w.add(k, vals[i]))
				}
				data, r := w.finish()
				elapsed := time.Since(start)
				runtime.ReadMemStats(&after)
				if w.spoolErr != nil {
					t.Fatal(w.spoolErr)
				}
				if old.Sum == "" {
					old = r
				} else if old != r {
					t.Fatal("exact row")
				}
				var got []byte
				spilled := w.spool != nil
				if spilled {
					got, e = os.ReadFile(w.spool.Name())
					must(e)
				} else {
					got = data
				}
				if fmt.Sprintf("%x", sha256.Sum256(got)) != r.Sum || int64(len(got)) != r.Size || arm == 1 && (spilled != (r.Size > 16<<20)) {
					t.Fatal("exact bytes/threshold", r, spilled)
				}
				t.Logf("rows=%d rep=%d arm=%d bytes=%d spilled=%t alloc=%d wall=%s", len(keys), rep, arm, r.Size, spilled, after.TotalAlloc-before.TotalAlloc, elapsed)
				w.close()
			}
		}
	}
}
