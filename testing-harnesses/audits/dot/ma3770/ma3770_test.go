package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestMA3770PressureWheels(t *testing.T) {
	for _, label := range []string{"pydantic-core", "sqlglot"} {
		t.Run(label, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", label+".whl"))
			mustOK(t, e)
			env, c, _, done := f34ZipCall(t, newAuthLab(t), "wheel", raw)
			defer done()
			cap := int64(20808)
			if label == "sqlglot" {
				cap = 25504
			}
			for _, pressure := range []bool{true, false} {
				budget := int64(32 << 20)
				if pressure {
					budget = cap
				}
				env.Cache = newRepReadCache(budget)
				var rejected int
				segs, e := zipParseRejectedBacking(c, &rejected)
				mustOK(t, e)
				if (rejected > 0) != pressure {
					t.Fatal("archive was not on requested admission path")
				}
				key := -1
				for i, z := range segs {
					if len(z.index) == 0 || len(z.units) < 2 || z.outLen < 256 {
						continue
					}
					sk, e := repIRParseSkeleton(z.skel, int(max(z.plainLen, 1)))
					mustOK(t, e)
					if sk.Codec != repIRPred {
						continue
					}
					var m int64
					for _, u := range z.units {
						m += int64(len(u))
					}
					cost := int64(len(z.skel)) + 224*int64(len(sk.Blocks)) + 80*int64(len(sk.Units)) + 4096
					if cost > cap/4 || m+int64(len(z.units))*int64(unsafe.Sizeof([]byte(nil))) > 4096 {
						continue
					}
					if pressure && (m == 0 || m > int64(rejected)/4) {
						continue
					}
					if key < 0 || z.outLen > segs[key].outLen {
						key = i
					}
				}
				if key < 0 {
					t.Fatal("no qualifying authentic seeker")
				}
				q := segs[key]
				seek, e := zipSeekRejectedBacking(c, key, &q, rejected)
				mustOK(t, e)
				if seek == nil {
					t.Fatal("missing exact restart structure")
				}
				for i, old := range q.units {
					now, e := seek.unit(c, i)
					mustOK(t, e)
					if !bytes.Equal(old, now) {
						t.Fatal("unit bytes changed")
					}
					if len(old) > 0 && (unsafe.SliceData(now) != unsafe.SliceData(old)) != pressure {
						t.Fatal("wrong expected unit ownership")
					}
				}
				off, n := q.out+q.outLen/5, min(4096, q.outLen/5)
				env.Cache = newRepReadCache(budget)
				f34Range(t, c, raw, off, n)
				f34Range(t, c, raw, off+1, min(n, 99))
			}
			t.Log("MA3770 exact: authentic clips and unit bytes; rejected detached, admitted shared")
		})
	}
	// A larger otherwise eligible backing is not by itself permission to copy.
	u := [][]byte{make([]byte, 4050), make([]byte, 512)}
	if got := zipDetachedSeekUnits(u, 1<<20); unsafe.SliceData(got[0]) != unsafe.SliceData(u[0]) {
		t.Fatal("overbudget copy")
	}
}
