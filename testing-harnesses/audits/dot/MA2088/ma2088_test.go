//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2088CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}

var ma2088Rec *authRecord
var ma2088Hash [32]byte

func TestMA2088ExactAuthorityPieceWork(t *testing.T) {
	defer ma2088Mode.Store(0)
	for _, n := range []int{1, 16, 256, 4096, 16384} {
		rec := &authRecord{SHA: sha256.Sum256([]byte("synthetic valid object metadata")), Size: 16777216, Form: authFormDelta, Gen: 9, Depth: 1,
			Bases: []xdBaseRef{{sha256.Sum256([]byte("synthetic base identity")), 19}}, Sketch: []uint64{7, 42}}
		for i := range n {
			seed := binary.AppendUvarint([]byte("piece-"), uint64(i))
			rec.Pieces = append(rec.Pieces, authPiece{sha256.Sum256(seed), []int64{1, 127, 128, 16383, 16384, 32768}[i%6]})
		}
		data, e := rec.marshal()
		if e != nil {
			t.Fatal(e)
		}
		ma2088Mode.Store(0)
		want, e := unmarshalAuthRecord(data)
		if e != nil {
			t.Fatal(e)
		}
		identity := authProgIdentity(want)
		for _, m := range []int64{0, 1, 2, 3} {
			ma2088Mode.Store(m)
			got, e := unmarshalAuthRecord(data)
			if e != nil || !reflect.DeepEqual(got, want) || authProgIdentity(got) != identity {
				t.Fatal("exact piece/identity ledger", n, m, e)
			}
		}
		iters := max(24, 20000/n)
		for rep := range 7 {
			for arm := range 4 {
				m := int64((rep + arm) % 4)
				ma2088Mode.Store(m)
				for _, scope := range []string{"parse", "identity", "both"} {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, start := ma2088CPU(t), time.Now()
					for range iters {
						switch scope {
						case "parse":
							r, e := unmarshalAuthRecord(data)
							if e != nil {
								t.Fatal(e)
							}
							ma2088Rec = r
						case "identity":
							ma2088Hash = authProgIdentity(want)
						default:
							r, e := unmarshalAuthRecord(data)
							if e != nil {
								t.Fatal(e)
							}
							ma2088Hash = authProgIdentity(r)
						}
					}
					cpu, wall := ma2088CPU(t)-c, time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("MA2088 row pieces=%d scope=%s repeat=%d mode=%d iterations=%d cpu=%d wall=%d alloc=%d", n, scope, rep, m, iters, cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
	_ = fmt.Sprintf("%x", ma2088Hash[:4])
}
