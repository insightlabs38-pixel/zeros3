package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogRemoteSlots1195(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1195_ROOT")
	for _, f := range []struct{ name, path, sum string }{{"elf", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", "e6cee5d7efb0844c3174cc7dcbaa978ab127849cb68101b01a07b5363cfb3117"}, {"dex", "dex111-corpus/loop-20302.dex", "300b9bfca43691ddfef33bc0dc21f871b148f11195b3010320df73bf6bb22c03"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.path))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.sum {
			t.Fatal("source", e)
		}
		for rot := 0; rot < 3; rot++ {
			for j := 0; j < 2; j++ {
				slots := 2 * ((rot + j) % 2)
				t.Run(fmt.Sprintf("%s/rot=%d/slots=%d", f.name, rot, slots), func(t *testing.T) {
					oldSlots, oldMem, oldDisk := remoteDemandSlots, remoteCacheBytes, remoteDiskCacheBytes
					remoteDemandSlots, remoteCacheBytes, remoteDiskCacheBytes = slots, 2*remotePageBytes, 0
					defer func() { remoteDemandSlots, remoteCacheBytes, remoteDiskCacheBytes = oldSlots, oldMem, oldDisk }()
					origin, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer origin.Close()
					if e = origin.CreateBucket("remote-packs"); e != nil {
						t.Fatal(e)
					}
					creds := Credentials{AccessKeyID: "LOCAL1195TESTACCESS", SecretAccessKey: "LocalOnlySlots1195DummySecret"}
					t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
					t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
					srv := NewServer(origin, creds, "us-east-1")
					var link pace521Link
					ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if link.enabled.Load() && r.Method == http.MethodGet {
							link.gets.Add(1)
							time.Sleep(20 * time.Millisecond)
							srv.ServeHTTP(pace521Writer{w, &link}, r)
							return
						}
						srv.ServeHTTP(w, r)
					}))
					defer ts.Close()
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					avail, total, e := statfsSpace(dir)
					if e != nil || avail < 2*spaceFloorAuto(total)+(32<<20) {
						t.Fatal("actual fixture headroom", avail, total, e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					const size = 128 << 10
					const num = 48
					for i := 0; i < num; i++ {
						b := raw[i*size : (i+1)*size]
						end := s.beginOp()
						ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: size})
						if e != nil {
							end()
							t.Fatal(e)
						}
						_, e = s.commitIngested("b", fmt.Sprintf("obj-%02d", i), ing, "application/octet-stream", nil, putCondition{})
						end()
						if e != nil {
							t.Fatal(e)
						}
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: "slots1195", Region: "us-east-1"}); e != nil {
						t.Fatal(e)
					}
					if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
						t.Fatal(e)
					}
					if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: false}); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					original := map[string][]byte{}
					for _, p := range s.packSnap().packs {
						b, e := os.ReadFile(p.path)
						if e != nil || int64(len(b)) != p.size {
							t.Fatal("actual original pack", e)
						}
						original[p.path] = b
					}
					opt := DefaultRemoteOffloadOptions()
					opt.Apply = true
					opt.BundleBelow = 0
					off, e := s.remoteOffload(opt)
					if e != nil || off.Packs < 2 {
						t.Fatal("actual offload multiple", off.Packs, e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					rs, e := remoteStoreFor(dir)
					if e != nil || cap(rs.bg) != remoteFanout-slots || cap(rs.sem) != remoteFanout {
						t.Fatal("actual shared semaphore", e)
					}
					type pack struct {
						path string
						body *remoteBody
						raw  []byte
					}
					var packs []pack
					const window = 256 << 10
					for _, p := range s.packSnap().packs {
						b := remoteBodyAt(p.path)
						if b != nil && b.side.IndexOffset > packHeaderSize+window {
							if int64(len(original[p.path])) != b.side.Size {
								t.Fatal("exact captured pack identity")
							}
							packs = append(packs, pack{p.path, b, original[p.path]})
						}
					}
					if len(packs) < 2 {
						t.Fatal("actual packed source windows")
					}
					slices.SortFunc(packs, func(a, b pack) int {
						if a.path < b.path {
							return -1
						}
						if a.path > b.path {
							return 1
						}
						return 0
					})
					var wg sync.WaitGroup
					errCh := make(chan error, 8)
					var bgBytes atomic.Int64
					var done atomic.Bool
					startCh := make(chan struct{})
					link.enabled.Store(true)
					start := time.Now()
					for k := 0; k < 8; k++ {
						wg.Go(func() {
							<-startCh
							p := packs[k%len(packs)]
							fd, e := os.Open(p.path)
							if e != nil {
								errCh <- e
								return
							}
							defer fd.Close()
							b := make([]byte, window)
							for i := 0; i < 6; i++ {
								extent := p.body.side.IndexOffset - int64(packHeaderSize) - window
								off := int64(packHeaderSize) + (int64(k*window/2+i*window) % max(extent, 1))
								n, e := p.body.readAtCtx(remoteBackgroundCtx, fd, b, off, false)
								if e != nil || n != len(b) || !bytes.Equal(b, p.raw[off:off+int64(n)]) {
									errCh <- fmt.Errorf("exact background native pack range %d %v", n, e)
									return
								}
								bgBytes.Add(int64(n))
							}
						})
					}
					close(startCh)
					bgFinished := make(chan time.Duration, 1)
					go func() { wg.Wait(); done.Store(true); bgFinished <- time.Since(start) }()
					defer func() {
						if !done.Load() {
							<-bgFinished
						}
					}()
					var service, sojourn []time.Duration
					overlap := 0
					for i := 0; i < num; i++ {
						offered := start.Add(time.Duration(i) * 20 * time.Millisecond)
						if d := time.Until(offered); d > 0 {
							time.Sleep(d)
						}
						if !done.Load() {
							overlap++
						}
						at := time.Now()
						_, m, e := s.headServed("b", fmt.Sprintf("obj-%02d", i))
						if e != nil {
							t.Fatal(e)
						}
						off := int64((i * 4096) % (size - 4096))
						b, e := s.readServedRange(m, off, off+4096)
						if e != nil || !bytes.Equal(b, raw[i*size+int(off):i*size+int(off)+4096]) {
							t.Fatal("exact foreground", i, e)
						}
						service = append(service, time.Since(at))
						sojourn = append(sojourn, time.Since(offered))
					}
					wall := <-bgFinished
					close(errCh)
					for e := range errCh {
						if e != nil {
							t.Fatal(e)
						}
					}
					link.enabled.Store(false)
					if overlap < 8 || bgBytes.Load() != 8*6*window {
						t.Fatal("actual overlap or bg bytes", overlap, bgBytes.Load())
					}
					slices.Sort(service)
					slices.Sort(sojourn)
					t.Logf("slots1195 family=%s rot=%d reserved=%d overlap=%d foreground=%d p95_ns=%d p99_ns=%d sojourn95_ns=%d bulk_ns=%d bulk_bytes=%d gets=%d origin_bytes=%d avail=%d floor=%d", f.name, rot, slots, overlap, num, service[(num-1)*95/100].Nanoseconds(), service[(num-1)*99/100].Nanoseconds(), sojourn[(num-1)*95/100].Nanoseconds(), wall.Nanoseconds(), bgBytes.Load(), link.gets.Load(), link.bytes.Load(), avail, 2*spaceFloorAuto(total))
					for i := 0; i < num; i++ {
						_, m, e := s.headServed("b", fmt.Sprintf("obj-%02d", i))
						if e != nil {
							t.Fatal(e)
						}
						b, e := s.readServedRange(m, 0, size)
						if e != nil || !bytes.Equal(b, raw[i*size:(i+1)*size]) {
							t.Fatal("full original body", i, e)
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("deep", e, v.Issues)
					}
				})
			}
		}
	}
}
