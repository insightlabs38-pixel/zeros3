package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA2459FullRemoteVerify(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	oldCache := remoteCacheBytes
	oldSmall, oldPack, oldDisk, oldAhead := smallObjectSegments, directPackTarget, remoteDiskCacheBytes, remoteReadahead
	smallObjectSegments = false
	directPackTarget = 256 << 10
	remoteDiskCacheBytes = 0
	remoteReadahead = true
	defer func() {
		smallObjectSegments = oldSmall
		directPackTarget = oldPack
		remoteDiskCacheBytes = oldDisk
		remoteReadahead = oldAhead
		ma2456Coalesce.Store(false)
		ma2459Mark = nil
		remoteCacheBytes = oldCache
	}()
	const oBytes = 1_500_000
	for _, name := range []string{"generated", "nginx"} {
		t.Run(name, func(t *testing.T) {
			var body []byte
			if name == "generated" {
				body = b4Body(2458, 3*oBytes)
			} else {
				f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), "nginx-1.28.3.tar.gz"))
				mustOK(t, e)
				r, e := gzip.NewReader(f)
				mustOK(t, e)
				body = make([]byte, 3*oBytes)
				_, e = io.ReadFull(r, body)
				mustOK(t, e)
				mustOK(t, r.Close())
				mustOK(t, f.Close())
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 3 {
				_, e = s.PutObject("b", fmt.Sprintf("obj%d", i), body[i*oBytes:(i+1)*oBytes], "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			moved, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			if moved.PacksMoved < 4 {
				t.Fatal("insufficient bundle membership")
			}
			backend := newDF22Remote(t)
			s = df23Offload(t, dir, backend, "")
			defer s.Close()
			shared := false
			objects := map[string]int{}
			for _, p := range s.packSnap().packs {
				if b := remoteBodyAt(p.path); b != nil {
					objects[b.side.Key]++
					shared = shared || objects[b.side.Key] > 1
				}
			}
			if !shared {
				t.Fatal("no actual multi-member bundles")
			}
			var base []byte
			for _, cap := range []int64{1 << 20, 4 << 20, oldCache} {
				for rep := range 4 {
					for j := range 3 {
						mode := (rep + j) % 3
						ma2456Coalesce.Store(mode == 2)
						closeRemoteStore(dir)
						remoteCacheBytes = cap
						r, e := remoteStoreFor(dir)
						mustOK(t, e)
						var phase [5][3]int64
						marks := 0
						ma2459Mark = func(i int) {
							phase[i] = [3]int64{r.stats.Gets.Load(), r.stats.GetBytes.Load(), r.stats.Evictions.Load()}
							marks++
						}
						start := time.Now()
						prev := r.snapshot()
						calls := ma2458GroupCalls.Load()
						got, e := s.Verify(true)
						ma2459Mark = nil
						mustOK(t, e)
						if marks != len(phase) {
							t.Fatalf("wrong hook count: %d", marks)
						}
						limit := time.Now().Add(4 * time.Second)
						for r.ahead.Load() != 0 && time.Now().Before(limit) {
							time.Sleep(time.Millisecond)
						}
						if r.ahead.Load() != 0 {
							t.Fatal("outstanding prefetch")
						}
						duration := time.Since(start)
						d := remoteStatsDelta(r.snapshot(), prev)
						groups := ma2458GroupCalls.Load() - calls
						if !got.OK() || got.CurrentRootCount != 3 {
							t.Fatalf("full remote verify failed: %+v", got)
						}
						res, e := json.Marshal(got)
						mustOK(t, e)
						if base == nil {
							base = res
						}
						if !bytes.Equal(base, res) {
							t.Fatal("public deep Verify report differs", name, mode, rep)
						}
						if (mode == 2) != (groups > 0) {
							t.Fatalf("unexpected dispatch activation %s mode %d calls %d", name, mode, groups)
						}
						t.Logf("MA2459 row lane=%s cap=%d rep=%d mode=%d grouped_calls=%d gets=%d bytes=%d evictions=%d ns=%d phases=%v", name, cap, rep, mode, groups, d.Gets, d.GetBytes, d.Evictions, duration.Nanoseconds(), phase)
					}
				}
			}
		})
	}
}
