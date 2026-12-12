//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2122CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2122FullSealedOpen(t *testing.T) {
	splitJournalWriter(t)
	defer ma2119Mode.Store(0)
	for _, scenario := range []struct {
		name    string
		batches []int
		wide    bool
	}{{"short", []int{32, 32, 32, 32, 32, 32, 32, 32}, false}, {"mixed", []int{2400, 32, 32}, true}} {
		t.Run(scenario.name, func(t *testing.T) {
			ma2119Mode.Store(0)
			l := newAuthLab(t)
			var keys []string
			var seed [16]byte
			for i, n := range scenario.batches {
				for j := 0; j < n; j++ {
					key := fmt.Sprintf("s%02d-%04d", i, j)
					if scenario.wide && (i == 0 || scenario.name == "balanced" && i == 1) {
						var blob []byte
						binary.LittleEndian.PutUint64(seed[:8], uint64(j))
						for k := 0; k < 15; k++ {
							binary.LittleEndian.PutUint64(seed[8:], uint64(k))
							h := sha256.Sum256(seed[:])
							blob = append(blob, h[:]...)
						}
						key += "-" + hex.EncodeToString(blob)
					}
					l.put(key, []byte("exact native sealed segment source"))
					keys = append(keys, key)
				}
				if e := l.s.nsConsolidate(true); e != nil {
					t.Fatal(e)
				}
				rep := df40Seal(t, l.s)
				if rep.NewSegments != 1 {
					t.Fatal("each batch must seal a distinct segment", rep)
				}
			}
			l.close()
			for rep := 0; rep < 7; rep++ {
				for arm := 0; arm < 3; arm++ {
					mode := []int32{0, 1, 4}[(rep+arm)%3]
					ma2119Mode.Store(mode)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, cpu0 := time.Now(), ma2122CPU(t)
					handles := make([]*Store, 8)
					for i := range handles {
						s, e := OpenStoreShared(l.dir)
						if e != nil {
							t.Fatal(e)
						}
						if e = s.journal.log.sealedVerified(); e != nil {
							s.Close()
							t.Fatal(e)
						}
						handles[i] = s
					}
					cpu, wall := ma2122CPU(t)-cpu0, time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA2122 row case=%s rep=%d mode=%d opens=%d alloc=%d cpu=%d wall=%d", scenario.name, rep, mode, len(handles), b.TotalAlloc-a.TotalAlloc, cpu, wall)
					for _, s := range handles {
						for _, k := range []string{keys[0], keys[len(keys)/2], keys[len(keys)-1]} {
							want := l.want[k]
							_, got, e := s.GetObject("b", k)
							if e != nil || !bytes.Equal(got, want) {
								s.Close()
								t.Fatal("exact active survivor", k, e)
							}
						}
						if e := s.Close(); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
		})
	}
}
