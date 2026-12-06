package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestMA184SignedPutPanel(t *testing.T) {
	src, e := os.ReadFile(filepath.Join(os.Getenv("LR119_CORPUS"), "curl-8.13.0.tar.gz"))
	if e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 40<<20)
	for i := 0; i < len(b); i += len(src) {
		copy(b[i:], src)
	}
	for _, clients := range []int{1, 4} {
		t.Run(fmt.Sprint(clients), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			c, stop := newDF20Client(t, s, clients)
			defer stop()
			if e = c.put("origin", b, 0); e != nil {
				t.Fatal(e)
			}
			_, truth := repManifestOf(t, s, "b", "origin")
			for rep := range 4 {
				start := make(chan struct{})
				errs := make([]error, clients)
				times := make([]int64, clients)
				var wg sync.WaitGroup
				keys := make([]string, clients)
				for i := range clients {
					keys[i] = fmt.Sprintf("probe-%d-%d", rep, i)
					wg.Go(func() {
						<-start
						at := time.Now()
						errs[i] = c.put(keys[i], b, 0)
						times[i] = time.Since(at).Nanoseconds()
					})
				}
				at := time.Now()
				close(start)
				wg.Wait()
				elapsed := time.Since(at).Nanoseconds()
				for i, e := range errs {
					if e != nil {
						t.Fatal(e)
					}
					_, got := repManifestOf(t, s, "b", keys[i])
					if got.ObjectSHA256 != truth.ObjectSHA256 || !slices.Equal(got.Chunks, truth.Chunks) {
						t.Fatal("canonical PUT bytes changed")
					}
				}
				fmt.Printf("MA184PUT %d %d %d %d\n", clients, rep, elapsed, slices.Max(times))
			}
			payload, _, e := c.do("GET", "/b/probe-0-0", nil)
			if e != nil || !bytes.Equal(payload, b) {
				t.Fatal("signed GET changed", e)
			}
		})
	}
}
