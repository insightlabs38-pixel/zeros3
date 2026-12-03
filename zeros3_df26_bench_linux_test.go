package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func df26RSS() int64 {
	b, _ := os.ReadFile("/proc/self/status")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "VmRSS:") {
			n, _ := strconv.ParseInt(strings.Fields(l)[1], 10, 64)
			return n << 10
		}
	}
	return 0
}

// TestDF26MemoryBound (ZEROS3_DF26_MEM=1, slot count in ZEROS3_DF26_SLOTS:
// 0 default, -1 unbounded) streams n concurrent 16 MiB signed PUTs, then
// GETs, through one in-process server and reports peak RSS above the start,
// peak heap in use and wall time per phase. Client bodies are generated as
// they are sent, so the process's memory is the server's.
func TestDF26MemoryBound(t *testing.T) {
	if os.Getenv("ZEROS3_DF26_MEM") == "" {
		t.Skip("set ZEROS3_DF26_MEM=1")
	}
	for _, n := range []int{1, 8, 32, 96, 192} {
		s, err := OpenStore(t.TempDir())
		mustOK(t, err)
		s.ingestSlots.n, _ = strconv.Atoi(os.Getenv("ZEROS3_DF26_SLOTS"))
		mustOK(t, s.CreateBucket("b"))
		c, stop := newDF20Client(t, s, n)
		runtime.GC()
		base := df26RSS()
		var peak, peakHeap atomic.Int64
		done := make(chan struct{})
		go func() {
			var ms runtime.MemStats
			for {
				select {
				case <-done:
					return
				case <-time.After(5 * time.Millisecond):
				}
				if r := df26RSS(); r > peak.Load() {
					peak.Store(r)
				}
				runtime.ReadMemStats(&ms)
				if h := int64(ms.HeapInuse); h > peakHeap.Load() {
					peakHeap.Store(h)
				}
			}
		}()
		t0 := time.Now()
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, _ := http.NewRequest("PUT", c.base+fmt.Sprintf("/b/k%d", i), io.LimitReader(rand.NewChaCha8([32]byte{byte(i), byte(i >> 8)}), 16<<20))
				req.ContentLength = 16 << 20
				signTestRequest(t, req, c.signer, req.URL.Path, "", nil, time.Now(), &signOpts{payloadHash: "UNSIGNED-PAYLOAD"})
				resp, err := c.http.Do(req)
				mustOK(t, err)
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				if resp.StatusCode != 200 {
					t.Errorf("PUT %d: %d", i, resp.StatusCode)
				}
			}()
		}
		wg.Wait()
		put := time.Since(t0)
		pr, ph := peak.Load(), peakHeap.Load()
		runtime.GC()
		peak.Store(0)
		peakHeap.Store(0)
		t0 = time.Now()
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req, _ := http.NewRequest("GET", c.base+fmt.Sprintf("/b/k%d", i), nil)
				signTestRequest(t, req, c.signer, req.URL.Path, "", nil, time.Now(), nil)
				resp, err := c.http.Do(req)
				mustOK(t, err)
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}()
		}
		wg.Wait()
		close(done)
		t.Logf("slots=%d waits=%d shed=%d n=%d base RSS %d MiB; PUT peak RSS +%d MiB heap %d MiB %v; GET peak RSS +%d MiB heap %d MiB %v", s.ingestSlots.n, s.ingestSlots.waits.Load(), s.ingestSlots.shed.Load(), n, base>>20, (pr-base)>>20, ph>>20, put, (peak.Load()-base)>>20, peakHeap.Load()>>20, time.Since(t0))
		stop()
		s.Close()
	}
}
