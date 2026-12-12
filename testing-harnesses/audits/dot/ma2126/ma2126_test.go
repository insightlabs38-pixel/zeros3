//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2126CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2126SealScheduleCacheBoundary(t *testing.T) {
	splitJournalWriter(t)
	defer ma2119Mode.Store(0)
	for _, scenario := range []struct {
		name    string
		batches []int
		wide    bool
	}{{"rising", []int{32, 80, 160, 320, 640, 1280, 2400}, true}, {"mixed", []int{2400, 32, 32}, true}} {
		t.Run(scenario.name, func(t *testing.T) {
			ma2119Mode.Store(0)
			l := newAuthLab(t)
			var keys []string
			var seed [16]byte
			for i, n := range scenario.batches {
				for j := 0; j < n; j++ {
					key := fmt.Sprintf("s%02d-%04d", i, j)
					if scenario.wide && (i == 0 || scenario.name == "rising") {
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
			j := filepath.Join(l.dir, "journal", journalHistoryDir)
			entries, e := os.ReadDir(j)
			if e != nil {
				t.Fatal(e)
			}
			var paths []string
			for _, v := range entries {
				if !v.IsDir() {
					paths = append(paths, filepath.Join(j, v.Name()))
				}
			}
			l.close()
			for _, advised := range []bool{false, true} {
				t.Run(fmt.Sprintf("advised=%v", advised), func(t *testing.T) {
					if advised {
						if e := ma2126Advise(paths); e != nil {
							t.Skipf("owned-fixture cache advice unavailable: %v", e)
						}
					}
					for rep := 0; rep < 7; rep++ {
						for arm := 0; arm < 2; arm++ {
							m := int32(12 * ((rep + arm) % 2))
							ma2119Mode.Store(m)
							runtime.GC()
							var elapsed, cpu, read, allocated int64
							for k := 0; k < 8; k++ {
								if advised {
									if e := ma2126Advise(paths); e != nil {
										t.Fatal(e)
									}
								}
								before := satCounterFile("/proc/self/io")
								var a, b runtime.MemStats
								runtime.ReadMemStats(&a)
								start, cpu0 := time.Now(), ma2126CPU(t)
								st, e := OpenStoreShared(l.dir)
								if e != nil {
									t.Fatal(e)
								}
								if e = st.journal.log.sealedVerified(); e != nil {
									st.Close()
									t.Fatal(e)
								}
								elapsed += time.Since(start).Nanoseconds()
								cpu += ma2126CPU(t) - cpu0
								after := satCounterFile("/proc/self/io")
								runtime.ReadMemStats(&b)
								allocated += int64(b.TotalAlloc - a.TotalAlloc)
								if _, ok := after["read_bytes"]; ok {
									read += after["read_bytes"] - before["read_bytes"]
								}
								key := keys[len(keys)/2]
								_, got, e := st.GetObject("b", key)
								if !bytes.Equal(got, l.want[key]) || e != nil {
									st.Close()
									t.Fatal("exact sealed survivor", e)
								}
								if e = st.Close(); e != nil {
									t.Fatal(e)
								}
							}
							t.Logf("MA2126 row case=%s advised=%v rep=%d mode=%d opens=8 alloc=%d cpu=%d wall=%d process_read_bytes=%d",
								scenario.name, advised, rep, m, allocated, cpu, elapsed, read)
						}
					}
				})
			}
		})
	}
}

func ma2126Advise(paths []string) error {
	for _, p := range paths {
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		// POSIX_FADV_DONTNEED only for this test's owned immutable fixture.
		_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
		f.Close()
		if errno != 0 {
			return errno
		}
	}
	return nil
}
