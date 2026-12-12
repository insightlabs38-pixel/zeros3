//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma2125CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2125SealBufferScheduling(t *testing.T) {
	splitJournalWriter(t)
	defer ma2119Mode.Store(0)
	for _, scenario := range []struct {
		name    string
		batches []int
		wide    bool
	}{{"rising", []int{32, 80, 160, 320, 640, 1280, 2400}, true}, {"falling", []int{2400, 1280, 640, 320, 160, 80, 32}, true}, {"alternating", []int{32, 2400, 80, 1280, 160, 640, 320}, true}} {
		t.Run(scenario.name, func(t *testing.T) {
			ma2119Mode.Store(0)
			l := newAuthLab(t)
			var keys []string
			var seed [16]byte
			for i, n := range scenario.batches {
				for j := 0; j < n; j++ {
					key := fmt.Sprintf("s%02d-%04d", i, j)
					if scenario.wide {
						var blob []byte
						binary.LittleEndian.PutUint64(seed[:8], uint64(j+10000*i))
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
			l.open()
			storeid := l.s.formatSnapshot().StoreID
			j := filepath.Join(l.dir, "journal")
			prior, e := loadSealState(j, storeid)
			if e != nil || len(prior.segs) != len(scenario.batches) {
				t.Fatal("native segment panel", e)
			}
			var maxSize int64
			for _, s := range prior.segs {
				maxSize = max(maxSize, s.meta.Size)
			}
			for rep := 0; rep < 7; rep++ {
				for arm := 0; arm < 3; arm++ {
					mode := []int32{0, 4, 12}[(rep+arm)%3]
					ma2119Mode.Store(mode)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start, cpu0 := time.Now(), ma2125CPU(t)
					for range 32 {
						st, e := loadSealState(j, storeid)
						if e != nil || !bytes.Equal(st.desc.encode(), prior.desc.encode()) {
							t.Fatal("same native sealed descriptor", e)
						}
						if len(st.segs) != len(prior.segs) {
							t.Fatal("same native segments")
						}
						for i := range st.segs {
							if !slices.Equal(st.segs[i].idx, prior.segs[i].idx) {
								t.Fatal("authenticated index entries changed", i)
							}
						}
					}
					cpu, wall := ma2125CPU(t)-cpu0, time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("MA2125 row case=%s largest=%d segments=%d rep=%d mode=%d checks=32 alloc=%d cpu=%d wall=%d", scenario.name, maxSize, len(prior.segs), rep, mode, b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
			l.close()
			l.open()
			l.verifyOK("native sealed bytes after reopened verifier")
			for _, k := range []string{keys[0], keys[len(keys)/2], keys[len(keys)-1]} {
				want := l.want[k]
				if got := l.read(k, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
					t.Fatal("exact pinned survivors", k)
				}
			}
		})
	}
}
