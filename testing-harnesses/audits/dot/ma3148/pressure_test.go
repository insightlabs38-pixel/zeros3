//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/metrics"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA3148NPMPressure(t *testing.T) {
	root := os.Getenv("MA3148_FIXTURES")
	raw, e := os.ReadFile(filepath.Join(root, "raw/manifest.tsv"))
	mustOK(t, e)
	arm, e := strconv.Atoi(os.Getenv("MA3148_ARM"))
	mustOK(t, e)
	if arm < 0 || arm > 1 {
		t.Fatal("bad experiment arm")
	}
	l := newAuthLab(t)
	l.s.writeBinaryManifests = true
	latest := map[string]string{}
	writes := 0
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 4 || !strings.HasPrefix(f[0], "three/build/") || len(f[2]) != 64 {
			t.Fatal("unqualified fixture plan")
		}
		if d, err := hex.DecodeString(f[2]); err != nil || len(d) != 32 {
			t.Fatal("invalid fixture digest")
		}
		if latest[f[0]] == f[2] {
			continue
		}
		x, e := os.ReadFile(filepath.Join(root, "tmp", "obj", f[2]))
		mustOK(t, e)
		if fmt.Sprintf("%x", sha256.Sum256(x)) != f[2] || strconv.Itoa(len(x)) != f[3] {
			t.Fatal("member changed", f[0])
		}
		_, e = l.s.PutObject("b", f[0], x, "application/octet-stream", nil)
		mustOK(t, e)
		latest[f[0]] = f[2]
		writes++
	}
	if len(latest) < 3 || writes < len(latest)*3 {
		t.Fatal("fixture lacks release histories", len(latest), writes)
	}
	l.close()
	l.open()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	ma3123Mode.Store(uint32(arm))
	defer ma3123Mode.Store(0)
	ma3123Raw.Store(0)
	ma3123Packed.Store(0)
	ma3123Rejected.Store(0)
	done, settled := make(chan struct{}), make(chan struct{})
	var peakObjects, peakGo atomic.Uint64
	go func() {
		defer close(settled)
		ticker := time.NewTicker(8 * time.Millisecond)
		defer ticker.Stop()
		ticks := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}, {Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
		for {
			metrics.Read(ticks)
			peakObjects.Store(max(peakObjects.Load(), ticks[0].Value.Uint64()))
			held := ticks[1].Value.Uint64() - ticks[2].Value.Uint64()
			peakGo.Store(max(peakGo.Load(), held))
			select {
			case <-done:
				return
			case <-ticker.C:
			}
		}
	}()
	p := df24NoCache(defaultServeOptimizePolicy())
	start, cpu := time.Now(), fb13CPU()
	rep, e := l.s.AuthorityOptimize(t.Context(), p)
	wall, cycles := time.Since(start), fb13CPU()-cpu
	close(done)
	<-settled
	runtime.ReadMemStats(&after)
	mustOK(t, e)
	if rep.Failed != 0 || rep.Applied == 0 {
		t.Fatal("pressure case did not qualify applied output", rep.Applied, rep.Failed)
	}
	outcome := sha256.Sum256([]byte(df39Outcome(t, l.s)))
	l.close()
	l.open()
	for key, id := range latest {
		_, b, e := l.s.GetObject("b", key)
		mustOK(t, e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != id {
			t.Fatal("reopened source output changed", key)
		}
	}
	t.Logf("MA3148_RESULT arm=%d keys=%d versions=%d applied=%d written=%d outcome=%x raw=%d compact=%d refused=%d sampled_heap=%d sampled_go=%d alloc=%d gc=%d cpu_ns=%d wall_ns=%d", arm, len(latest), writes, rep.Applied, rep.Written, outcome, ma3123Raw.Load(), ma3123Packed.Load(), ma3123Rejected.Load(), peakObjects.Load(), peakGo.Load(), after.TotalAlloc-before.TotalAlloc, after.NumGC-before.NumGC, cycles.Nanoseconds(), wall.Nanoseconds())
}
