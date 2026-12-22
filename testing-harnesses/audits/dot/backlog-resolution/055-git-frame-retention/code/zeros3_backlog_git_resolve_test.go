package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogGitResolve55(t *testing.T) {
	for _, env := range []string{"GENERATED", "HIREDIS"} {
		t.Run(env, func(t *testing.T) {
			path := os.Getenv("ZEROS3_GIT55_" + env)
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			fi, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			for trial := 0; trial < 6; trial++ {
				p, e := repGTParsePackAt(f, fi.Size(), repGTSHA1, repGTDefaultLimits())
				if e != nil {
					t.Fatal(e)
				}
				runtime.GC()
				var start, end runtime.MemStats
				runtime.ReadMemStats(&start)
				var peak atomic.Uint64
				peak.Store(start.HeapAlloc)
				stop := make(chan struct{})
				done := make(chan struct{})
				go func() {
					defer close(done)
					tick := time.NewTicker(2 * time.Millisecond)
					defer tick.Stop()
					var m runtime.MemStats
					for {
						select {
						case <-stop:
							return
						case <-tick.C:
							runtime.ReadMemStats(&m)
							for x := peak.Load(); m.HeapAlloc > x && !peak.CompareAndSwap(x, m.HeapAlloc); x = peak.Load() {
							}
						}
					}
				}()
				at := time.Now()
				stats, e := p.Resolve()
				elapsed := time.Since(at)
				close(stop)
				<-done
				runtime.ReadMemStats(&end)
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				for i := range p.Entries {
					v := &p.Entries[i]
					h.Write(v.ID)
					h.Write(binary.LittleEndian.AppendUint64(nil, uint64(v.RSize)))
					fmt.Fprintf(h, "/%d/%d/%d;", v.Type, v.Base, v.Depth)
				}
				t.Logf("trial=%d entries=%d pack=%d stats=%+v exact=%x elapsed=%s peak_delta=%d allocated=%d", trial, len(p.Entries), fi.Size(), stats, h.Sum(nil), elapsed, peak.Load()-start.HeapAlloc, end.TotalAlloc-start.TotalAlloc)
			}
		})
	}
}
