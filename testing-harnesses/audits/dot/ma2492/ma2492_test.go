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

func TestMA2492DemandOrderedPrefetch(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	oldSmall, oldPack, oldDisk, oldAhead := smallObjectSegments, directPackTarget, remoteDiskCacheBytes, remoteReadahead
	oldPage, oldDecoded := remoteCacheBytes, verifyWholeReuseBudget
	smallObjectSegments = false
	directPackTarget = 2 << 20
	remoteDiskCacheBytes = 0
	remoteReadahead = true
	defer func() {
		smallObjectSegments = oldSmall
		directPackTarget = oldPack
		remoteDiskCacheBytes = oldDisk
		remoteReadahead = oldAhead
		remoteCacheBytes = oldPage
		verifyWholeReuseBudget = oldDecoded
		ma2467Mark = nil
		ma2492Ordered = false
	}()
	const count, sz = 6, 3 << 20
	f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-8.24.0.tar.gz"))
	mustOK(t, e)
	g, e := gzip.NewReader(f)
	mustOK(t, e)
	rawTar := make([]byte, count*sz)
	_, e = io.ReadFull(g, rawTar)
	mustOK(t, e)
	mustOK(t, g.Close())
	mustOK(t, f.Close())
	for _, lane := range []string{"curl-edited", "generated-disjoint"} {
		t.Run(lane, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			roots := 0
			for i := range count {
				if lane == "generated-disjoint" {
					_, e = s.PutObject("b", fmt.Sprintf("obj-%d", i), b4Body(7410+i, sz), "application/octet-stream", nil)
					mustOK(t, e)
					roots++
					continue
				}
				body := rawTar[i*sz : (i+1)*sz]
				edit := bytes.Clone(body)
				for j := 1; j <= 4; j++ {
					copy(edit[i*1000+j*(sz/5):], b4Body(74100+i*10+j, 8192))
				}
				for v, d := range [][]byte{body, edit} {
					_, e = s.PutObject("b", fmt.Sprintf("obj-%d-%d", i, v), d, "application/octet-stream", nil)
					mustOK(t, e)
					roots++
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			moved, e := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			if moved.PacksMoved < 4 {
				t.Fatal("not enough physical packs")
			}
			backend := newDF22Remote(t)
			s = df23Offload(t, dir, backend, "")
			defer s.Close()
			var reference []byte
			for _, page := range []int64{4, 64} {
				for rep := range 5 {
					for j := range 3 {
						arm := (rep + j) % 3
						ma2492Ordered = arm == 2
						closeRemoteStore(dir)
						remoteCacheBytes = page << 20
						verifyWholeReuseBudget = 64 << 20
						r, e := remoteStoreFor(dir)
						mustOK(t, e)
						var phase [5][3]int64
						ma2467Mark = func(i int) {
							phase[i] = [3]int64{r.stats.Gets.Load(), r.stats.GetBytes.Load(), r.stats.Evictions.Load()}
						}
						start := time.Now()
						a, b, o := lr741Fresh.Load(), lr741Uses.Load(), ma2492Flushed.Load()
						before := r.snapshot()
						result, e := s.Verify(true)
						ma2467Mark = nil
						mustOK(t, e)
						end := time.Now().Add(4 * time.Second)
						for r.ahead.Load() != 0 && time.Now().Before(end) {
							time.Sleep(time.Millisecond)
						}
						if r.ahead.Load() != 0 {
							t.Fatal("outstanding prefetch")
						}
						after := remoteStatsDelta(r.snapshot(), before)
						ns := time.Since(start).Nanoseconds()
						if !result.OK() || result.CurrentRootCount != roots {
							t.Fatalf("bad Verify report: %+v", result)
						}
						got, e := json.Marshal(result)
						mustOK(t, e)
						if reference == nil {
							reference = got
						}
						if !bytes.Equal(reference, got) {
							t.Fatal("changed proof report", lane, rep, arm)
						}
						fresh, uses := lr741Fresh.Load()-a, lr741Uses.Load()-b
						if fresh == 0 || uses < fresh {
							t.Fatal("missing schedule receipt")
						}
						t.Logf("MA2492 row lane=%s rep=%d arm=%d pages=%d ordered_windows=%d fresh=%d uses=%d gets=%d bytes=%d ns=%d phases=%v",
							lane, rep, arm, page, ma2492Flushed.Load()-o, fresh, uses, after.Gets, after.GetBytes, ns, phase)
					}
				}
			}
		})
	}
}
