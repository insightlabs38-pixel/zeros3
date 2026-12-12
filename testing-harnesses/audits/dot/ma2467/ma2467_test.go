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

func TestMA2467FullRemoteVerify(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	oldCache, oldWin := remoteCacheBytes, remoteScanWindow
	oldSmall, oldPack, oldDisk, oldAhead := smallObjectSegments, directPackTarget, remoteDiskCacheBytes, remoteReadahead
	smallObjectSegments = false
	directPackTarget = 12<<20
	remoteDiskCacheBytes = 0
	remoteReadahead = true
	defer func() {
		smallObjectSegments = oldSmall
		directPackTarget = oldPack
		remoteDiskCacheBytes = oldDisk
		remoteReadahead = oldAhead
		ma2467Align=false
		ma2467Mark = nil
		remoteCacheBytes,remoteScanWindow = oldCache,oldWin
	}()
	const oBytes = 7_500_000
	for _, name := range []string{"generated", "curl"} {
		t.Run(name, func(t *testing.T) {
			var body []byte
			if name == "generated" {
				body = b4Body(2458, 3*oBytes)
			} else {
				f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), "curl-8.24.0.tar.gz"))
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
			if moved.PacksMoved < 2 {
				t.Fatal("insufficient bundle membership")
			}
			backend := newDF22Remote(t)
			mustOK(t,RemoteInit(dir,remoteConfig{Endpoint:backend.url,Bucket:backend.bucket,Region:"us-east-1"}))
			s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
			opt:=DefaultRemoteOffloadOptions()
			opt.Apply=true
			opt.BundleBelow=24<<20
			opt.BundleTarget=64<<20
			opt.ignoreCohorts=true // deterministic layout fixture; not a default claim
			rep,e:=s.remoteOffload(opt);mustOK(t,e)
			if rep.Bundles==0{t.Fatalf("requested wide bundle did not form: %+v",rep)}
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
			for _,win:=range []int64{512<<10,4<<20}{
			for _, cap := range []int64{4 << 20, oldCache} {
				for rep := range 3 {
					for j := range 3 {
						mode := (rep + j) % 3
						ma2467Align=(mode==2)
						adjust0:=ma2467Adjust.Load()
						closeRemoteStore(dir)
						remoteCacheBytes,remoteScanWindow=cap,win
						r, e := remoteStoreFor(dir)
						mustOK(t, e)
						var phase [5][3]int64
						marks := 0
						ma2467Mark = func(i int) {
							phase[i] = [3]int64{r.stats.Gets.Load(), r.stats.GetBytes.Load(), r.stats.Evictions.Load()}
							marks++
						}
						start := time.Now()
						prev := r.snapshot()
						
						got, e := s.Verify(true)
						ma2467Mark = nil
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
						t.Logf("MA2467 row lane=%s window=%d cap=%d rep=%d mode=%d adjusted=%d gets=%d bytes=%d evictions=%d ns=%d phases=%v", name, win, cap, rep, mode, ma2467Adjust.Load()-adjust0, d.Gets, d.GetBytes, d.Evictions, duration.Nanoseconds(), phase)
					}
				}
			}
		}
		})
	}
}


func TestMA2467ScanPartition(t *testing.T){
 const page,win=16<<10,512<<10
 for _,base:=range []int64{0,7,17000,271234}{
  for _,n:=range []int64{1,win-1,win,win+1,2*win-1,2*win,2*win+1,19*win+1811}{
   pos,windows:=int64(0),int64(0)
   for pos<n{
    size:=ma2467SeedSize(base,pos,n,win,page)
    if size<=0||size>win||pos+size>n{t.Fatal("bad range")}
    pos+=size;windows++
   }
   if pos!=n||windows!=(n+win-1)/win{t.Fatal("changed partition cost",base,n,pos,windows)}
  }
 }
}
