package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma906Mode atomic.Int64

func ma906CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}
func TestMA906NativeCARIndex(t *testing.T) {
	for _, n := range []int{383, 16384} {
		for _, codec := range []uint64{carIdxSorted, carIdxMultihash} {
			for _, mixed := range []bool{false, true} {
				blocks := repTestBlocks(n, 96, int64(n)+int64(codec))
				p := &carRep{v2: true, indexCodec: codec, indexMode: carIndexDerived, prefixes: [][]byte{{1, 0x55, 0x12, 0x20}, {0x12, 0x20}, {1, 0x70, 0x12, 0x20}}, header: []byte{1, 2, 3}}
				for i, b := range blocks {
					if i > 0 && i%13 == 0 {
						b = blocks[i/13]
					}
					r := carRef{length: int64(len(b)), sum: sha256.Sum256(b), derived: true, prefix: i % 3}
					if mixed && i%3 == 0 {
						h := sha512.Sum512(b)
						r.derived = false
						r.cid = append([]byte{1, 0x55, 0x13, 0x40}, h[:]...)
					} else if mixed && i%5 == 0 {
						r.derived = false
						r.cid = append(binary.AppendUvarint([]byte{1, 0x55, 0}, uint64(len(b))), b...)
					}
					p.refs = append(p.refs, r)
				}
				ma906Mode.Store(0)
				expect := p.buildDerivedIndex()
				actual, valid, e := parseCARIndex(expect)
				if e != nil || !valid || actual != codec {
					t.Fatalf("baseline index failed %d %v %v", actual, valid, e)
				}
				for round := range 7 {
					for j := range 4 {
						arm := (round + j) % 4
						ma906Mode.Store(int64(arm))
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						w0, c0 := time.Now(), ma906CPU()
						for range 5 {
							if got := p.buildDerivedIndex(); !bytes.Equal(expect, got) {
								t.Fatalf("index differs n=%d codec=%d mixed=%v arm=%d", n, codec, mixed, arm)
							}
						}
						w, c := time.Since(w0).Microseconds(), ma906CPU()-c0
						runtime.ReadMemStats(&b)
						t.Logf("MA906 refs=%d codec=%d mixed=%v round=%d arm=%d size=%d cpu=%d wall=%d B=%d N=%d", n, codec, mixed, round, arm, len(expect), c, w, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
					}
				}
			}
		}
	}
	ma906Mode.Store(0)
}
