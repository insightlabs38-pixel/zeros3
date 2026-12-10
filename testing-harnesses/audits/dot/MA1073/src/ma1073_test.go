package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMA1073PackedWindowReuse(t *testing.T) {
	oldA, oldB := authWindowMin, authWindowSize
	defer func() { authWindowMin, authWindowSize = oldA, oldB }()
	authWindowMin, authWindowSize = 1<<20, 256<<10
	for _, price := range []bool{false, true} {
		v := authHistory(85649, 3, 6<<20)
		want := map[bool]string{false: "bbe0e6c573793c9fddc306db76221063da1bc46fa8fa46dfee985a6edce55e89", true: "bbe0e6c573793c9fddc306db76221063da1bc46fa8fa46dfee985a6edce55e89"}[price]
		for round := range 1 {
			for _, m := range []int64{1} {
				l := newAuthLab(t)
				l.s.writeBinaryManifests = true
				for i, b := range v {
					l.put(string(rune('a'+i)), b)
				}
				if _, e := l.s.finishAuthorityArchive(context.Background(), 0); e != nil {
					t.Fatal(e)
				}
				l.close()
				l.open()
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				at := time.Now()
				rep := l.migrate(AuthPolicy{Order: "oldest", MinSaving: .03, MaxDepth: 1, Workers: 2, WindowKiB: 256, SegmentKiB: 32, MaxReadAmp: -1, PriceCurrentStorage: price})
				dt := time.Since(at)
				runtime.ReadMemStats(&y)
				var pieces [][]authPiece
				for _, b := range v {
					r, e := l.s.authLoad(sha256.Sum256(b))
					if e != nil {
						t.Fatal(e)
					}
					if r != nil && r.Form == authFormDelta {
						pieces = append(pieces, r.Pieces)
					}
				}
				if len(pieces) < 1 {
					t.Fatalf("fixture not admitted result=%+v", rep.Plans)
				}
				enc, e := json.Marshal(pieces)
				if e != nil {
					t.Fatal(e)
				}
				sha := sha256.Sum256(enc)
				if fmt.Sprintf("%x", sha) != want {
					t.Fatal("physical piece names or lengths changed")
				}
				if _, e = l.s.finishAuthorityArchive(context.Background(), 0); e != nil {
					t.Fatal(e)
				}
				l.close()
				l.open()
				read := gf2SignedReader(t, l)
				for i, b := range v {
					if !bytes.Equal(read(string(rune('a'+i)), 0, 0), b) || !bytes.Equal(read(string(rune('a'+i)), 49117, 4096), b[49117:49117+4096]) {
						t.Fatal("signed body differs")
					}
				}
				t.Logf("MA1073 price=%v r=%d m=%d alloc=%d ns=%d hash=%x", price, round, m, y.TotalAlloc-x.TotalAlloc, dt.Nanoseconds(), sha)
				l.close()
				if e = os.RemoveAll(l.dir); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}
