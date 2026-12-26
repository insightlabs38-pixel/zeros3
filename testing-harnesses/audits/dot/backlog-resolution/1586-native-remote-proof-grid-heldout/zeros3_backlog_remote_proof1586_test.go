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

func TestBacklogRemoteProof1586(t *testing.T) {
	oldPage, oldMem, oldDisk, oldLog := remotePageBytes, remoteCacheBytes, remoteDiskCacheBytes, remoteRawBlockLog
	defer func() {
		remotePageBytes, remoteCacheBytes, remoteDiskCacheBytes, remoteRawBlockLog = oldPage, oldMem, oldDisk, oldLog
	}()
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
			time.Sleep(8 * time.Millisecond)
		}
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()
	source := map[string][]byte{}
	for name, path := range map[string]string{"go": filepath.Join(runtime.GOROOT(), "pkg", "tool", "linux_amd64", "compile"), "source": filepath.Join(runtime.GOROOT(), "pkg", "tool", "linux_amd64", "link")} {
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

	if _, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(root, repackOptions{Tier: "cold", TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: false, ConsolidateBelow: 16 << 20, ConsolidateMin: 1}); e != nil {
		t.Fatal(e)
	}
	type query struct {
		name   string
		off, n int64
	}
	var trace []query
	rnd := rand.New(rand.NewPCG(1586, 195))
	for i := 0; i < 64; i++ {
		name := []string{"go", "source"}[i%2]
		width := []int64{4096, 4096, 64 << 10, 256 << 10}[i%4]
		off := rnd.Int64N(int64(len(source[name])) - width)
		trace = append(trace, query{name, off, width})
	}
	// Second trace has clustered 4KiB accesses and a repeated hot set.
	for i := 0; i < 64; i++ {
		name := []string{"go", "source"}[i%2]
		width := []int64{4096, 64 << 10, 4096, 256 << 10}[i%4]
		off := int64(i/8)*262144 + int64(i%4)*4096
		trace = append(trace, query{name, off, width})
	}
	for _, geometry := range []struct {
		log  uint8
		page int64
	}{{14, 16 << 10}, {12, 4 << 10}, {12, 16 << 10}} {
		{
			log, page, disk := geometry.log, geometry.page, int64(4<<20)
			remotePageBytes, remoteRawBlockLog, remoteDiskCacheBytes = page, log, 0
			clone := filepath.Join(t.TempDir(), "copy")
			if e = os.CopyFS(clone, os.DirFS(root)); e != nil {
				t.Fatal(e)
			}
			if e = RemoteInit(clone, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Prefix: fmt.Sprintf("owned-1586-%d-%d", log, page), Region: "us-east-1"}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(clone)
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
			var indexBytes int64
			indexed := 0
			for _, pk := range s.packSnap().packs {
				if b := remoteBodyAt(pk.path); b != nil && b.side.ReadIndexBytes > 0 {
					ri := b.readIndex(pk.path)
					if ri == nil || ri.rawLog != log {
						t.Fatal("actual authenticated proof geometry", log)
					}
					indexBytes += int64(b.side.ReadIndexBytes)
					indexed++
				}
			}
			if indexed == 0 {
				t.Fatal("no actual remote raw read index")
			}
			t.Logf("remote1586 offload log=%d page=%d packs=%d objects=%d object_bytes=%d indexed_packs=%d index_bytes=%d stub_alloc=%d", log, page, rep.Packs, rep.Objects, rep.ObjectBytes, indexed, indexBytes, rep.StubBytes)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			closeRemoteStore(clone)
			remoteDiskCacheBytes = disk
			for pass := 0; pass < 2; pass++ {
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
					p0, d0, r0 := proof.Load(), decoded.Load(), records.Load()
					var latency []int64
					var logical int64
					for _, q := range trace[cohort*64 : (cohort+1)*64] {
						logical += q.n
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
					slices.Sort(latency)
					t.Logf("remote1586 log=%d page=%d disk_budget=%d pass=%d cohort=%d logical=%d proof_record_bytes=%d decoded_record_bytes=%d proof_records=%d gets=%d fetched=%d page_hits=%d misses=%d evictions=%d disk_hits=%d disk_writes=%d cache_charge=%d disk_charge=%d p50_ns=%d p95_ns=%d", log, page, disk, pass, cohort, logical, proof.Load()-p0, decoded.Load()-d0, records.Load()-r0, after.Gets-before.Gets, after.GetBytes-before.GetBytes, after.PageHits-before.PageHits, after.PageMisses-before.PageMisses, after.Evictions-before.Evictions, after.DiskHits-before.DiskHits, after.DiskWrites-before.DiskWrites, after.CacheBytes, after.DiskBytes, latency[len(latency)/2], latency[len(latency)*95/100])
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
	fmt.Println("remote1586 exact all arms")
}
