package main

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"runtime"
	"runtime/debug"
	"syscall"
	"testing"
	"time"
)

func ma3441ProcessCPU(t *testing.T) int64 {
	t.Helper()
	var x syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &x))
	return x.Utime.Nano() + x.Stime.Nano()
}

func TestMA3441UniformHeapPressure(t *testing.T) {
	useProductionLayout(t)
	df56Writer(t, true)
	defer ma3412UnitTrial.Store(0)
	defer ma3423FirstRoster.Store(false)
	defer ma3422Narrow.Store(false)
	setMode := func(mode int) {
		if mode&1 != 0 {
			ma3412UnitTrial.Store(3)
			ma3423FirstRoster.Store(true)
		} else {
			ma3412UnitTrial.Store(0)
			ma3423FirstRoster.Store(false)
		}
		ma3422Narrow.Store(mode&2 != 0)
	}
	oldLimit := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(oldLimit)
	for _, shape := range []string{"uniform"} {
		t.Run(shape, func(t *testing.T) {
			setMode(0)
			d := t.TempDir()
			old := segTargetBytes
			segTargetBytes = 64 << 20
			defer func() { segTargetBytes = old }()
			s, e := OpenStore(d)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			keys, loops, rounds := 768, 6, 6
			if shape == "mixed" {
				keys = 512
			}
			if os.Getenv("MA3441_RACE") == "1" {
				keys, loops, rounds = 192, 3, 2
			}
			body := func(label string, j, i int) []byte {
				prefix := []byte(fmt.Sprintf("%s/%03d/%04d", label, j, i))
				if shape != "mixed" || i%32 != 0 {
					return prefix
				}
				seed := int64(j*10000 + i + 344100)
				if label == "suffix" {
					seed += 23456
				}
				d := genRandomBytes(seed, 12<<10)
				copy(d, prefix)
				return d
			}
			put := func(label string, passes int) {
				for j := 0; j < passes; j++ {
					for i := 0; i < keys; i++ {
						_, e := s.PutObject("b", fmt.Sprintf("k/%04d", i), body(label, j, i), "text/plain", nil)
						mustOK(t, e)
					}
				}
			}
			put("prefix", 10)
			mustOK(t, s.nsConsolidate(true))
			base, _ := df104Published(s)
			put("suffix", 1)
			format := s.formatSnapshot()
			u, e := txnUnitsOf(d, format, true, nil)
			mustOK(t, e)
			if len(u) < keys*8 {
				t.Fatalf("fixture lost live unit population: %d", len(u))
			}
			want := nsDump(t, s)
			mustOK(t, s.Close())
			after, e := txnUnitsOf(d, format, true, nil)
			mustOK(t, e)
			if len(after) != len(u) {
				t.Fatalf("close changed active unit geometry: %d vs %d", len(after), len(u))
			}
			for mode := 0; mode < 4; mode++ {
				setMode(mode)
				again, e := txnUnitsOf(d, format, true, nil)
				mustOK(t, e)
				if len(again) != len(u) {
					t.Fatal("transferred roster changed size")
				}
				for i, a := range again {
					x := u[i]
					if x.off != a.off || x.first != a.first || x.n != a.n || string(x.tail) != string(a.tail) || string(x.frames) != string(a.frames) {
						t.Fatalf("mode %d changed roster row %d", mode, i)
					}
				}
				o, e := OpenStoreShared(d)
				mustOK(t, e)
				if got := nsDump(t, o); got != want {
					t.Fatalf("mode %d changed state", mode)
				}
				creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
				const region = "us-east-1"
				ts := httptest.NewServer(NewServer(o, creds, region))
				for i := 0; i < keys; i += max(1, keys/16) {
					got := getSyncObjectBytes(t, ts, creds, region, "b", fmt.Sprintf("k/%04d", i))
					if !bytes.Equal(got, body("suffix", 0, i)) {
						t.Fatalf("mode %d wrong bytes for key %d", mode, i)
					}
				}
				ts.Close()
				mustOK(t, o.Close())
			}
			for _, limit := range []int64{24 << 20, 64 << 20, 256 << 20} {
				debug.SetMemoryLimit(limit)
				for r := 0; r < rounds; r++ {
					for _, arm := range []int{r % 2, 1 - r%2} {
						mode := arm * 3
						setMode(mode)
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						cpu := ma3441ProcessCPU(t)
						begin := time.Now()
						for i := 0; i < loops; i++ {
							o, e := OpenStoreShared(d)
							mustOK(t, e)
							if off, _ := df104Published(o); off != base || o.txnPending != 0 {
								t.Fatal("same checkpoint and complete journal required")
							}
							mustOK(t, o.Close())
						}
						elapsed := time.Since(begin)
						cpu = ma3441ProcessCPU(t) - cpu
						runtime.ReadMemStats(&b)
						t.Logf("MA3441 sample limit=%d units=%d round=%d mode=%d opens=%d ns=%d cpuNS=%d bytes=%d gc=%d startHeap=%d", limit, len(u), r, mode, loops, elapsed.Nanoseconds(), cpu, b.TotalAlloc-a.TotalAlloc, b.NumGC-a.NumGC, a.HeapAlloc)
					}
				}
			}

		})
	}
	t.Log("MA3441 exact: signed warm shared reopen and unchanged published-prefix state")
}
