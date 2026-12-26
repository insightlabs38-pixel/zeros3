package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogRemoteBlockMeta1593(t *testing.T) {
	oldPage, oldMem, oldDisk := remotePageBytes, remoteCacheBytes, remoteDiskCacheBytes
	defer func() { remotePageBytes, remoteCacheBytes, remoteDiskCacheBytes = oldPage, oldMem, oldDisk }()
	remotePageBytes, remoteCacheBytes, remoteDiskCacheBytes = 16<<10, 1<<20, 0
	creds := Credentials{AccessKeyID: "LOCAL1572", SecretAccessKey: "OwnedLocalRangeGeometryFixture"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	receiver, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer receiver.Close()
	if e = receiver.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	handler := NewServer(receiver, creds, "us-east-1")
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			time.Sleep(time.Millisecond)
		}
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()
	source := map[string][]byte{}
	for name, path := range map[string]string{"go": "/tmp/zs-base179/zeros3.go", "source": "/tmp/zs-base195/zeros3.go"} {
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		b := make([]byte, 6<<20)
		_, e = io.ReadFull(f, b)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		source[name] = b
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"go", "source"} {
		b := source[name]
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("b", name, ing, "application/octet-stream", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(root, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: "owned-1572", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(root, repackOptions{Tier: "cold", TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: 12, ConsolidateBelow: 16 << 20, ConsolidateMin: 1}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	rep, e := s.remoteOffload(opt)
	if e != nil || rep.Packs < 2 || rep.VerifyBytes != rep.ObjectBytes {
		t.Fatal("native signed offload", rep, e)
	}
	tables := 0
	for _, pk := range s.packSnap().packs {
		if body := remoteBodyAt(pk.path); body != nil {
			if ri := body.readIndex(pk.path); ri != nil {
				for _, x := range ri.entries {
					if x.kind == remoteReadTable {
						tables++
					}
				}
			}
		}
	}
	if tables == 0 {
		t.Fatal("no actual native remote blocked tables")
	}
	t.Logf("remote1593 actual authenticated block tables=%d", tables)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	closeRemoteStore(root)
	t.Logf("remote1572 offloaded packs=%d objects=%d bytes=%d", rep.Packs, rep.Objects, rep.ObjectBytes)
	type query struct {
		name   string
		off, n int64
	}
	var trace []query
	rnd := rand.New(rand.NewPCG(1572, 195))
	for i := 0; i < 64; i++ {
		name := []string{"go", "source"}[i%2]
		off := rnd.Int64N(int64(len(source[name])) - 4096)
		trace = append(trace, query{name, off, 4096})
	}
	// Second trace has clustered 4KiB accesses and a repeated hot set.
	for i := 0; i < 64; i++ {
		name := []string{"go", "source"}[i%2]
		off := int64((i/8)%4)*131072 + int64(i%4)*4096 + int64(i%2)*8192
		trace = append(trace, query{name, off, 4096})
	}
	for _, reuse := range []bool{false, true} {
		{
			page, disk := int64(16<<10), int64(4<<20)
			remotePageBytes, remoteDiskCacheBytes = page, disk
			remoteBlockUse1593 = reuse
			clone := filepath.Join(t.TempDir(), "copy")
			if e = os.CopyFS(clone, os.DirFS(root)); e != nil {
				t.Fatal(e)
			}
			for pass := 0; pass < 2; pass++ {
				remoteBlockMap1593 = map[remoteBlockKey1593]packBlocks{}
				remoteBlockCharge1593 = 0
				s, e = OpenStore(clone)
				if e != nil {
					t.Fatal(e)
				}
				rs, e := remoteStoreFor(clone)
				if e != nil {
					t.Fatal(e)
				}
				var proof, decoded, records atomic.Int64
				s.packTrace = &packTrace{OnRecord: func(_ *[32]byte, _ int32, _ int64, st, lo uint32, _ byte, _, _ int64) {
					proof.Add(int64(st))
					decoded.Add(int64(lo))
					records.Add(1)
				}}
				for cohort := 0; cohort < 2; cohort++ {
					before := rs.snapshot()
					var c0, m0, h0 [2]int64
					for i := range c0 {
						c0[i] = remoteBlockCalls1593[i].Load()
						m0[i] = remoteBlockMiss1593[i].Load()
						h0[i] = remoteBlockHits1593[i].Load()
					}
					runtime.GC()
					var aa, bb runtime.MemStats
					runtime.ReadMemStats(&aa)
					p0, d0, r0 := proof.Load(), decoded.Load(), records.Load()
					var latency []int64
					for _, q := range trace[cohort*64 : (cohort+1)*64] {
						_, m, e := s.HeadObject("b", q.name)
						if e != nil {
							t.Fatal(e)
						}
						start := time.Now()
						rd := s.openObjectReader(m, byteRange{start: q.off, end: q.off + q.n - 1})
						p, e := io.ReadAll(&objectReaderIO{rd: rd})
						rd.close()
						latency = append(latency, time.Since(start).Nanoseconds())
						if e != nil || !bytes.Equal(p, source[q.name][q.off:q.off+q.n]) {
							t.Fatal("exact verified remote selected bytes", page, disk, pass, cohort, q, e)
						}
					}
					rs.fills.settle()
					after := rs.snapshot()
					runtime.ReadMemStats(&bb)
					t.Logf("remote1593 reuse=%v pass=%d cohort=%d planner_calls=%d planner_parses=%d planner_hits=%d reader_calls=%d reader_parses=%d reader_hits=%d retained_charge=%d process_alloc=%d", reuse, pass, cohort, remoteBlockCalls1593[0].Load()-c0[0], remoteBlockMiss1593[0].Load()-m0[0], remoteBlockHits1593[0].Load()-h0[0], remoteBlockCalls1593[1].Load()-c0[1], remoteBlockMiss1593[1].Load()-m0[1], remoteBlockHits1593[1].Load()-h0[1], remoteBlockCharge1593, bb.TotalAlloc-aa.TotalAlloc)
					slices.Sort(latency)
					t.Logf("remote1593 reuse=%v page=%d disk_budget=%d pass=%d cohort=%d logical=%d proof_record_bytes=%d decoded_record_bytes=%d proof_records=%d gets=%d fetched=%d page_hits=%d misses=%d evictions=%d disk_hits=%d disk_writes=%d cache_charge=%d disk_charge=%d p50_ns=%d p95_ns=%d", reuse, page, disk, pass, cohort, 64*4096, proof.Load()-p0, decoded.Load()-d0, records.Load()-r0, after.Gets-before.Gets, after.GetBytes-before.GetBytes, after.PageHits-before.PageHits, after.PageMisses-before.PageMisses, after.Evictions-before.Evictions, after.DiskHits-before.DiskHits, after.DiskWrites-before.DiskWrites, after.CacheBytes, after.DiskBytes, latency[len(latency)/2], latency[len(latency)*95/100])
				}
				s.packTrace = nil
				if pass == 1 {
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native full deep", page, disk, e, v.Issues)
					}
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				closeRemoteStore(clone)
			}
			if e = os.RemoveAll(clone); e != nil {
				t.Fatal(e)
			}
		}
	}
	if v, e := receiver.Verify(true); e != nil || !v.OK() {
		t.Fatal("native receiver deep", e, v.Issues)
	}
	fmt.Println("remote1593 exact all arms")
	remoteBlockUse1593 = false
	remoteBlockMap1593 = nil
}
