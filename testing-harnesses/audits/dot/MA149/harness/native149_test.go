package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA149VerifiedIndexCache(t *testing.T) {
	for _, n := range []int{16, 512, 8192} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			resetRemoteIndexTest149()
			defer resetRemoteIndexTest149()
			root := t.TempDir()
			s, e := OpenStore(root)
			must147(t, e)
			defer s.Close()
			native147Fixture(t, s, tierCold, 256<<10, 14, false, 300, nativeFixture149)
			st := s.packSnap()
			first := st.packs[0]
			f, e := os.Open(first.path)
			must147(t, e)
			info, e := f.Stat()
			must147(t, e)
			wire, e := buildRemoteReadIndex(f, info.Size(), first.id, 0)
			must147(t, e)
			must147(t, f.Close())
			if len(wire) == 0 {
				t.Fatal("no authentic encoded read index")
			}
			expected, e := parseRemoteReadIndex(wire)
			must147(t, e)
			side := remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: fmt.Sprintf("%x", sha256.Sum256(wire))}
			body := remoteBody{root: root, side: side}
			raw := append([]byte(nil), canonicalPackHeader[:]...)
			raw = append(raw, wire...)
			names := make([]string, n)
			for j := range names {
				names[j] = filepath.Join(root, fmt.Sprintf("index-%08d.stub", j))
				must147(t, os.WriteFile(names[j], raw, 0600))
				got := body.readIndex(names[j])
				if got == nil || len(got.entries) != len(expected.entries) {
					t.Fatal("stub index failed exact authentication")
				}
			}
			rr := rand.New(rand.NewSource(38742))
			zip := rand.NewZipf(rr, 1.09, 1, uint64(n-1))
			for _, kind := range []string{"mru", "zipf", "uniform"} {
				trace := make([]int, 8192)
				for i := range trace {
					trace[i] = n - 1
					if kind == "zipf" {
						trace[i] = int(zip.Uint64())
					}
					if kind == "uniform" {
						trace[i] = rr.Intn(n)
					}
				}
				for rep := 0; rep < 6; rep++ {
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := time.Now()
					for _, i := range trace {
						got := body.readIndex(names[i])
						if got == nil || got.bytes != expected.bytes {
							t.Fatal("warm cache dropped an expected payload")
						}
					}
					us := time.Since(t0).Nanoseconds()
					runtime.ReadMemStats(&b)
					fmt.Printf("IDX149\t%d\t%s\t%d\t%d\t%d\t%d\t%d\n", n, kind, rep, len(trace), us, b.TotalAlloc-a.TotalAlloc, len(wire))
				}
			}
		})
	}
}

const nativeFixture149 = 1
