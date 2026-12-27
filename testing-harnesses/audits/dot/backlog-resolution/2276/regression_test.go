package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func (r *remoteStore) fillBorrow2276(mode int, ctx context.Context, key string, size int64, pages []*remotePage, owned []int64, first int64, disk bool) {
	var wg sync.WaitGroup
	maxPages := max(1, r.pieceBytes()/remotePageBytes)
	var id remoteObjID
	if disk {
		id, disk = r.diskID(key)
	}
	if disk {
		// Pages the disk cache holds intact are published without a request.
		kept, cost := owned[:0], r.pageCost(len(owned))
		for _, idx := range owned {
			p := pages[idx-first]
			if data, ok := r.disk.get(id, idx, int(min(remotePageBytes, size-idx*remotePageBytes)), cost); ok {
				p.data = data
				r.settle([]*remotePage{p}, nil)
				continue
			}
			kept = append(kept, idx)
		}
		owned = kept
	}
	var all [][]byte
	if mode == 2 {
		all = make([][]byte, len(owned))
	}
	for lo := 0; lo < len(owned); {
		hi := lo + 1
		for hi < len(owned) && owned[hi] == owned[hi-1]+1 && int64(hi-lo) < maxPages {
			hi++
		}
		// A run is contiguous in the original (never mutated) acquisition vector.
		run := pages[owned[lo]-first : owned[hi-1]-first+1]
		var dst [][]byte
		if mode == 2 {
			dst = all[lo:hi:hi]
		} else {
			dst = make([][]byte, len(run))
		}
		for i, p := range run {
			start := p.k.idx * remotePageBytes
			p.data = make([]byte, min(remotePageBytes, size-start))
			dst[i] = p.data
		}
		rr := &remoteRun{first: run[0].k.idx, sent: time.Now()}
		for _, p := range run {
			p.run.Store(rr)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			cost := r.pageCost(len(run))
			done := 0 // pages are published as they arrive, so a reader need not wait for the whole GET
			err := r.getInto(ctx, key, size, run[0].k.idx*remotePageBytes, dst, func(i int) {
				if disk {
					r.disk.put(id, run[i].k.idx, run[i].data, cost)
				}
				if i == 0 {
					rr.firstAt.Store(time.Now().UnixNano())
				}
				rr.arrived.Add(int64(len(run[i].data)))
				r.settle(run[i:i+1], nil)
				done = i + 1
			})
			if done < len(run) {
				if context.Cause(ctx) == errRemoteDropped {
					err = errRemoteDropped
					r.stats.Dropped.Add(1)
					r.stats.DroppedPages.Add(int64(len(run) - done))
				}
				r.settle(run[done:], cmp.Or(err, errors.New("remote: range ended early")))
			}
		}()
		lo = hi
	}
	wg.Wait()
}

func TestBacklogBorrowedRemoteFill2276(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	origin, e := OpenStore(t.TempDir())
	must(e)
	defer origin.Close()
	must(origin.CreateBucket("remote-packs"))
	cred := Credentials{AccessKeyID: "LOCAL2276", SecretAccessKey: "OwnedPageVectorStudy"}
	srv := httptest.NewServer(NewServer(origin, cred, "us-east-1"))
	defer srv.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", cred.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", cred.SecretAccessKey)
	cfg := remoteConfig{Endpoint: srv.URL, Bucket: "remote-packs", Prefix: "borrow2276", Region: "us-east-1"}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	p, e := s.newPackBuilder(tierCold, nil, 48)
	must(e)
	var ids [][32]byte
	for i := 0; i < 48; i++ {
		b := raw[i*65536 : (i+1)*65536]
		id := sha256.Sum256(b)
		p.Add(id, b)
		ids = append(ids, id)
	}
	path, entries, e := p.Finish()
	must(e)
	physical, e := os.ReadFile(path)
	must(e)
	_, e = s.publishPack(tierCold, path, entries)
	must(e)
	must(s.Close())
	must(RemoteInit(root, cfg))
	s, e = OpenStore(root)
	must(e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	rep, e := s.remoteOffload(opt)
	must(e)
	if rep.Packs != 1 || !s.hasRemoteBodies() {
		t.Fatal("actual offloaded pack", rep)
	}
	st := s.packSnap()
	loc, ok := st.lookup(ids[0])
	if !ok {
		t.Fatal("locator")
	}
	body := remoteBodyAt(st.packs[loc.pack].path)
	if body == nil {
		t.Fatal("side")
	}
	side := body.side
	must(s.Close())
	if side.Offset != 0 || side.ObjectSize < int64(len(physical)) {
		t.Fatal("whole native pack geometry", side)
	}
	oldCache, oldAhead, oldHedge := remoteCacheBytes, remoteReadahead, remoteHedge
	remoteCacheBytes = 8 << 20
	remoteReadahead = false
	remoteHedge = false
	defer func() { remoteCacheBytes = oldCache; remoteReadahead = oldAhead; remoteHedge = oldHedge }()
	for _, n := range []int64{16, 128} {
		for _, fragment := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-%t", n, fragment), func(t *testing.T) {
				for rep := 0; rep < 2; rep++ {
					for j := 0; j < 3; j++ {
						mode := (rep + j) % 3
						dir := filepath.Join(t.TempDir(), "cache")
						newClient := func() *remoteStore {
							r := newRemoteStore(cfg)
							r.disk = openRemoteDiskCache(dir, 32<<20, &r.stats)
							if r.disk == nil {
								t.Fatal("actual disk cache unavailable")
							}
							r.noteObject(side)
							return r
						}
						fill := func(r *remoteStore, ctx context.Context, first, last int64, allow bool) []*remotePage {
							if !r.fills.startDemand() {
								t.Fatal("admission")
							}
							defer r.fills.doneDemand()
							pages, owned := r.acquire(side.Key, first, last)
							if mode == 0 {
								r.fill(ctx, side.Key, side.ObjectSize, pages, owned, first, true)
							} else {
								r.fillBorrow2276(mode, ctx, side.Key, side.ObjectSize, pages, owned, first, true)
							}
							for _, p := range pages {
								<-p.ready
								if p.err != nil {
									if allow {
										continue
									}
									t.Fatal(p.err)
								}
								at := p.k.idx * remotePageBytes
								if !bytes.Equal(p.data, physical[at:min(at+remotePageBytes, int64(len(physical)))]) {
									t.Fatal("exact page", p.k.idx)
								}
							}
							return pages
						}
						r := newClient()
						if fragment {
							// Native cached pages from actual signed reads partition the acquisition vector.
							for k := int64(2); k < n; k += 4 {
								fill(r, context.Background(), k, k, false)
							}
						}
						startStats := r.snapshot()
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						_ = fill(r, context.Background(), 0, n-1, false)
						elapsed := time.Since(start)
						runtime.ReadMemStats(&after)
						d := remoteStatsDelta(r.snapshot(), startStats)
						if d.Gets == 0 || d.DiskWrites == 0 {
							t.Fatal("actual network and disk fills required", d)
						}
						t.Logf("mode=%d rep=%d cold=%d fragmented=%t gets=%d bytes=%d diskWrites=%d alloc=%d wall=%s", mode, rep, n, fragment, d.Gets, d.GetBytes, d.DiskWrites, after.TotalAlloc-before.TotalAlloc, elapsed)
						r.close()
						r = newClient()
						_ = fill(r, context.Background(), 0, n-1, false)
						d = r.snapshot()
						if d.Gets != 0 || d.DiskHits != n {
							t.Fatal("actual disk restart", d)
						}
						// Cancelled fresh acquisition, all owned pages must settle, then clean retry.
						ctx, cancel := context.WithCancel(context.Background())
						cancel()
						failed := fill(r, ctx, n, n+3, true)
						count := 0
						for _, p := range failed {
							if p.err != nil {
								count++
							}
						}
						if count == 0 {
							t.Fatal("cancel should fail cold pages")
						}
						fresh := fill(r, context.Background(), n, n+3, false)
						for _, p := range fresh {
							if p.err != nil || errors.Is(p.err, context.Canceled) {
								t.Fatal("retry", p.err)
							}
						}
						r.close()
					}
				}
			})
		}
	}
	// Native ordinary CAS read and digest on the actual offloaded source.
	s, e = OpenStore(root)
	must(e)
	defer s.Close()
	for i, id := range ids {
		b, e := s.casRead(id)
		must(e)
		if !bytes.Equal(b, raw[i*65536:(i+1)*65536]) {
			t.Fatal("native source proof")
		}
	}
}
