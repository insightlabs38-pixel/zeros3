package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func ma360Setup(t testing.TB) (string, *remoteBody) {
	t.Helper()
	wire := ma355Fixture(t, 0)
	p := filepath.Join(t.TempDir(), "stub.pack")
	if err := os.WriteFile(p, append(make([]byte, packHeaderSize), wire...), 0600); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(wire)
	return p, &remoteBody{side: remoteSidecar{ReadIndexBytes: int64(len(wire)), ReadIndexSHA256: hex.EncodeToString(hash[:])}}
}
func ma360Drop(t testing.TB, p string, remote *remoteBody) {
	t.Helper()
	c := &remoteReadIndexes
	k := remoteReadIndexKey{p, remote.side.ReadIndexSHA256}
	c.Lock()
	defer c.Unlock()
	if v := c.m[k]; v != nil {
		c.used -= v.index.bytes
		c.unlink(v)
		delete(c.m, k)
	}
}
func ma360Burst(p string, b *remoteBody, n int) []*remoteReadIndex {
	ready := make(chan struct{})
	got := make([]*remoteReadIndex, n)
	var wg sync.WaitGroup
	for i := range got {
		wg.Go(func() { <-ready; got[i] = b.readIndex(p) })
	}
	close(ready)
	wg.Wait()
	return got
}
func TestMA360ColdBurst(t *testing.T) {
	p, b := ma360Setup(t)
	for _, n := range []int{1, 4, 16, 64} {
		var count int64
		for i := 0; i < 9; i++ {
			ma360Drop(t, p, b)
			before := ma360Reads.Load()
			got := ma360Burst(p, b, n)
			if got[0] == nil {
				t.Fatal("missing index")
			}
			for _, ri := range got {
				if ri != got[0] {
					t.Fatal("inconsistent verified index")
				}
			}
			count += ma360Reads.Load() - before
		}
		t.Logf("clients %d, reserved stub reads %d over 9 cold bursts", n, count)
		if os.Getenv("MA360_COALESCE") == "1" && count != 9 {
			t.Fatal("unjoined same-key loads", n, count)
		}
	}
}
func BenchmarkMA360Burst(b *testing.B) {
	p, body := ma360Setup(b)
	for _, n := range []int{1, 4, 16, 64} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			init := ma360Reads.Load()
			rounds := 0
			for b.Loop() {
				ma360Drop(b, p, body)
				got := ma360Burst(p, body, n)
				if got[0] == nil {
					b.Fatal("empty")
				}
				rounds++
			}
			b.ReportMetric(float64(ma360Reads.Load()-init)/float64(rounds), "stubreads/op")
		})
	}
}

func TestMA360MissingThenAvailable(t *testing.T) {
	p, body := ma360Setup(t)
	tmp := p + ".saved"
	if err := os.Rename(p, tmp); err != nil {
		t.Fatal(err)
	}
	got := ma360Burst(p, body, 16)
	for _, ri := range got {
		if ri != nil {
			t.Fatal("missing stub accepted")
		}
	}
	if err := os.Rename(tmp, p); err != nil {
		t.Fatal(err)
	}
	got = ma360Burst(p, body, 16)
	if got[0] == nil {
		t.Fatal("prior failure poisoned the reread")
	}
	for _, ri := range got {
		if ri != got[0] {
			t.Fatal("wrong verified reread")
		}
	}
}

func TestMA360DistinctPaths(t *testing.T) {
	p, body := ma360Setup(t)
	const n = 80
	var paths [n]string
	got := make([]*remoteReadIndex, n)
	for i := range paths {
		paths[i] = fmt.Sprintf("%s-%03d", p, i)
		if err := os.Link(p, paths[i]); err != nil {
			t.Fatal(err)
		}
	}
	barrier := make(chan struct{})
	var active sync.WaitGroup
	for i := range paths {
		active.Go(func() { <-barrier; got[i] = body.readIndex(paths[i]) })
	}
	close(barrier)
	active.Wait()
	seen := make(map[*remoteReadIndex]struct{}, n)
	for i, ri := range got {
		if ri == nil {
			t.Fatal("no verified read for", i)
		}
		seen[ri] = struct{}{}
		if body.readIndex(paths[i]) != ri {
			t.Fatal("wrong identity or unexpectedly evicted", i)
		}
		ma360Drop(t, paths[i], body)
	}
	if len(seen) != n {
		t.Fatal("independent paths were conflated")
	}
}
