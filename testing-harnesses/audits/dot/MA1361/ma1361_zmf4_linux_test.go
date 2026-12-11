package main

import (
	"bytes"
	"fmt"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA1361CompactRefFused(t *testing.T) {
	for _, m := range df71Manifests() {
		b, e := encodeCompactManifest(m)
		if e != nil {
			continue
		}
		for _, refs := range []bool{false, true} {
			for _, text := range []bool{false, true} {
				a, v, e := decodeCompactManifest(b, refs, text)
				mustOK(t, e)
				q, w, e := ma1361Compact(b, refs, text)
				mustOK(t, e)
				if !reflect.DeepEqual(a, q) || !bytes.Equal(v, w) {
					t.Fatal("valid shape mismatch", m.ManifestUUID, refs, text)
				}
			}
		}
	}
	for _, n := range []int{1, 1024, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			m := df66Manifest(n, 0, 0, 0)
			b, e := encodeCompactManifest(m)
			mustOK(t, e)
			baseline, rows, e := decodeCompactManifest(b, true, true)
			mustOK(t, e)
			refs, w, e := ma1361Compact(b, true, true)
			mustOK(t, e)
			if !reflect.DeepEqual(refs, baseline) || !bytes.Equal(rows, w) {
				t.Fatal("wide decode mismatch")
			}
			reps := max(24, 16384/n)
			for pair := range 7 {
				for slot := range 2 {
					mode := (slot + pair) % 2
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					q := 0
					for range reps {
						var m manifestV1
						var e error
						if mode == 0 {
							m, _, e = decodeCompactManifest(b, true, true)
						} else {
							m, _, e = ma1361Compact(b, true, true)
						}
						if e != nil || len(m.Chunks) != n {
							t.Fatal(e)
						}
						q += len(m.Chunks[0].SHA256)
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&z)
					if q != 64*reps {
						t.Fatal("result not materialized")
					}
					t.Logf("MA1361 n=%d pair=%d mode=%d reps=%d ns=%d alloc=%d", n, pair, mode, reps, elapsed.Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
