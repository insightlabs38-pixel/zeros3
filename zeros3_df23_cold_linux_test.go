package main

import (
	"fmt"
	mrand "math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestDF23BenchCold (opt-in: ZEROS3_DF23_COLD=1) measures one workload end to
// end under each cold encoding: PUT, move to cold, recode (repack), offload
// through the DF22 network simulator, then cold-cache reads. Encodings:
//
//	raw-noindex  DF22: raw records, stubs without a read index
//	raw          raw records with the DF23 read index
//	deflate      cold packs recoded with DEFLATE records (codec 1, pre-DF23)
//	lzrcN        cold packs recoded with LZRC records of 1<<N byte blocks
//
// ZEROS3_DF22_CORPUS/ZEROS3_DF22_SET select DF20 histories (or synthetic),
// ZEROS3_DF22_NETS the networks ("rtt_ms:mbit"), ZEROS3_DF23_OPS the reads.
func TestDF23BenchCold(t *testing.T) {
	if os.Getenv("ZEROS3_DF23_COLD") != "1" {
		t.Skip("set ZEROS3_DF23_COLD=1")
	}
	set := cmpOr(os.Getenv("ZEROS3_DF22_SET"), "synthetic")
	rec := openDF22Receipts(t)
	encs := strings.Split(cmpOr(os.Getenv("ZEROS3_DF23_ENCODINGS"), "raw-noindex,raw,deflate,lzrc15"), ",")
	nets := strings.Split(cmpOr(os.Getenv("ZEROS3_DF22_NETS"), "50:100"), ",")
	ops := strings.Split(cmpOr(os.Getenv("ZEROS3_DF23_OPS"), "whole,r4k,r16k,r64k,r1m,near"), ",")
	samples := 100
	fmt.Sscan(cmpOr(os.Getenv("ZEROS3_DF22_SAMPLES"), "100"), &samples)
	for _, enc := range encs {
		pending := false
		for _, nv := range nets {
			for _, op := range ops {
				pending = pending || !rec.have[fmt.Sprintf("cold/%s/%s/%s/%s", set, enc, nv, op)]
			}
		}
		if !pending {
			continue
		}
		t.Run(enc, func(t *testing.T) { df23ColdEncoding(t, rec, set, enc, nets, ops, samples) })
	}
}

func df23ResetCaches(dir string) {
	remoteStores.Delete(filepath.Clean(dir))
	packDicts.Lock()
	clear(packDicts.m)
	packDicts.order = nil
	packDicts.Unlock()
	remoteReadIndexes.Lock()
	remoteReadIndexes.m, remoteReadIndexes.order, remoteReadIndexes.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	remoteReadIndexes.Unlock()
}

func df23ColdEncoding(t *testing.T, rec *df22Receipts, set, enc string, nets, ops []string, samples int) {
	dir, objs, net := df23ColdFixture(t, rec, set, enc, samples)
	for _, nv := range nets {
		var rttMS, mbit int
		fmt.Sscanf(nv, "%d:%d", &rttMS, &mbit)
		df23ColdReads(t, rec, dir, net, []int{rttMS, mbit}, objs, set, enc, nv, ops, samples)
	}
}

// df23ColdFixture builds the offloaded store of one encoding, recording its
// fixture receipt and local cold reads.
func df23ColdFixture(t *testing.T, rec *df22Receipts, set, enc string, samples int) (string, []df22Object, *df22Net) {
	r := newDF22Remote(t)
	net := newDF22Net(r.url)
	proxy := httptest.NewServer(net)
	t.Cleanup(proxy.Close)
	dir := t.TempDir()
	// Manifests stay files and small objects' chunks are packed raw, so every
	// encoding offloads the same data: no cold pack holds a live manifest.
	oldSeg := smallObjectSegments
	smallObjectSegments = false
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	objs := df22Corpus(t, s, set)
	s.Close()
	smallObjectSegments = oldSeg
	copt := defaultCompactOptions()
	copt.Compress = false
	if _, err := compactStore(dir, copt); err != nil {
		t.Fatal(err)
	}
	if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	fixture := map[string]any{"Set": set, "Encoding": enc, "Objects": len(objs)}
	var logical int64
	for _, o := range objs {
		logical += o.size
	}
	fixture["Logical"] = logical
	if enc == "deflate" || strings.HasPrefix(enc, "lzrc") {
		oldNative, oldLog := nativeColdRecords, nativeBlockLog
		nativeColdRecords = enc != "deflate"
		if nativeColdRecords {
			fmt.Sscanf(enc, "lzrc%d", &nativeBlockLog)
		}
		cpu0, t0 := df22CPU(), time.Now()
		res, err := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
		nativeColdRecords, nativeBlockLog = oldNative, oldLog
		if err != nil {
			t.Fatal(err)
		}
		fixture["RecodeWallS"], fixture["RecodeCPUS"] = time.Since(t0).Seconds(), (df22CPU() - cpu0).Seconds()
		fixture["RecodeRead"], fixture["RecodeWritten"] = res.BytesRead, res.BytesWritten
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	codecs := map[string]int{}
	var packBytes, stored int64
	for _, p := range s.packSnap().packs {
		packBytes += p.size
		_, entries, err := loadPackFile(p.path)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			codecs[fmt.Sprint(e.codec)]++
			stored += int64(e.stored)
		}
	}
	fixture["PackBytes"], fixture["StoredBytes"], fixture["Codecs"] = packBytes, stored, codecs
	s.Close()
	// Local cold reads first: the decode cost without a network.
	df23ColdReads(t, rec, dir, nil, nil, objs, set, enc, "local", []string{"whole", "r4k"}, samples)
	if err := RemoteInit(dir, remoteConfig{Endpoint: proxy.URL, Bucket: r.bucket, Region: "us-east-1"}); err != nil {
		t.Fatal(err)
	}
	remoteReadIndexBuild = enc != "raw-noindex"
	oldRawLog := remoteRawBlockLog
	if enc == "raw64" {
		remoteRawBlockLog = 16
	}
	defer func() { remoteRawBlockLog = oldRawLog }()
	s, err = OpenStore(dir)
	if err == nil {
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		var rep RemoteOffloadReport
		rep, err = s.remoteOffload(opt)
		fixture["Offload"] = rep
		s.Close()
	}
	remoteReadIndexBuild = true
	if err != nil {
		t.Fatal(err)
	}
	rec.add(t, fmt.Sprintf("coldfixture/%s/%s/%d", set, enc, time.Now().UnixNano()), fixture)
	return dir, objs, net
}

// TestDF23BenchConcurrent (opt-in: ZEROS3_DF23_CONC=1): 1, 2, 8 and 32
// clients read random 64 KiB ranges (and whole objects) of an offloaded store
// at once; each client count starts from a cold cache.
func TestDF23BenchConcurrent(t *testing.T) {
	if os.Getenv("ZEROS3_DF23_CONC") != "1" {
		t.Skip("set ZEROS3_DF23_CONC=1")
	}
	set := cmpOr(os.Getenv("ZEROS3_DF22_SET"), "synthetic")
	enc := cmpOr(os.Getenv("ZEROS3_DF23_ENCODINGS"), "lzrc16")
	nv := cmpOr(os.Getenv("ZEROS3_DF22_NETS"), "20:1000")
	var rttMS, mbit int
	fmt.Sscanf(nv, "%d:%d", &rttMS, &mbit)
	rec := openDF22Receipts(t)
	dir, objs, net := df23ColdFixture(t, rec, set, enc, 20)
	for _, op := range []string{"r64k", "whole"} {
		for _, clients := range []int{1, 2, 8, 32} {
			cell := fmt.Sprintf("conc/%s/%s/%s/%s/%d", set, enc, nv, op, clients)
			if rec.have[cell] {
				continue
			}
			df23ResetCaches(dir)
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			rs, _ := remoteStoreFor(dir)
			net.set(time.Duration(rttMS)*time.Millisecond, mbit)
			before := rs.snapshot()
			per := map[string]int{"r64k": 64, "whole": 4}[op]
			var mu sync.Mutex
			var lat []time.Duration
			var useful int64
			var wg sync.WaitGroup
			cpu0, t0 := df22CPU(), time.Now()
			for c := range clients {
				wg.Add(1)
				go func() {
					defer wg.Done()
					rng := mrand.New(mrand.NewSource(int64(c)*31 + 7))
					for range per {
						o := objs[rng.Intn(len(objs))]
						lo, hi := int64(0), o.size-1
						if op == "r64k" {
							lo = rng.Int63n(max(1, o.size-64<<10))
							hi = lo + 64<<10 - 1
						}
						st := time.Now()
						n, err := df22ReadRange(s, o.key, lo, hi)
						if err != nil {
							t.Error(err)
							return
						}
						mu.Lock()
						lat = append(lat, time.Since(st))
						useful += n
						mu.Unlock()
					}
				}()
			}
			wg.Wait()
			wall := time.Since(t0)
			net.set(0, 0)
			d := remoteStatsDelta(rs.snapshot(), before)
			s.Close()
			rec.add(t, cell, map[string]any{"Set": set, "Encoding": enc, "Net": nv, "Op": op, "Clients": clients, "N": len(lat),
				"P50ms": df22Pct(lat, .5), "P95ms": df22Pct(lat, .95), "P99ms": df22Pct(lat, .99), "WallMs": wall.Milliseconds(),
				"MBps": float64(useful) / wall.Seconds() / 1e6, "Gets": d.Gets, "GetBytes": d.GetBytes, "Waits": d.Waits,
				"CPUms": (df22CPU() - cpu0).Milliseconds()})
		}
	}
}

// df23ColdReads runs each op with a cold cache (a fresh remote store per op).
func df23ColdReads(t *testing.T, rec *df22Receipts, dir string, net *df22Net, link []int, objs []df22Object, set, enc, nv string, ops []string, samples int) {
	for _, op := range ops {
		cell := fmt.Sprintf("cold/%s/%s/%s/%s", set, enc, nv, op)
		if rec.have[cell] {
			continue
		}
		df23ResetCaches(dir)
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		var rs *remoteStore
		if net != nil {
			net.set(time.Duration(link[0])*time.Millisecond, link[1])
			rs, _ = remoteStoreFor(s.root)
		}
		rng := mrand.New(mrand.NewSource(int64(len(op)) * 7919))
		type sample struct {
			key    string
			lo, hi int64
		}
		var plan []sample
		switch op {
		case "whole":
			for _, o := range objs {
				plan = append(plan, sample{o.key, 0, o.size - 1})
			}
		case "near": // repeated nearby 4 KiB ranges: 8 per locality
			for range samples / 8 {
				o := objs[rng.Intn(len(objs))]
				base := rng.Int63n(max(1, o.size-(256<<10)))
				for range 8 {
					lo := base + rng.Int63n(256<<10)
					plan = append(plan, sample{o.key, lo, lo + 4<<10 - 1})
				}
			}
		default:
			size := map[string]int64{"r4k": 4 << 10, "r16k": 16 << 10, "r64k": 64 << 10, "r1m": 1 << 20}[op]
			for range samples {
				o := objs[rng.Intn(len(objs))]
				lo := rng.Int63n(max(1, o.size-size))
				plan = append(plan, sample{o.key, lo, lo + size - 1})
			}
		}
		var before RemoteStatsSnapshot
		var req0, in0 int64
		if rs != nil {
			before, req0, in0 = rs.snapshot(), net.requests.Load(), net.bytesIn.Load()
		}
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		alloc0, cpu0, t0 := ms.TotalAlloc, df22CPU(), time.Now()
		var lat []time.Duration
		var useful int64
		for _, p := range plan {
			st := time.Now()
			n, err := df22ReadRange(s, p.key, p.lo, p.hi)
			if err != nil {
				t.Fatal(err)
			}
			lat = append(lat, time.Since(st))
			useful += n
		}
		wall := time.Since(t0)
		runtime.ReadMemStats(&ms)
		v := map[string]any{"Set": set, "Encoding": enc, "Net": nv, "Op": op, "N": len(plan),
			"P50ms": df22Pct(lat, .5), "P95ms": df22Pct(lat, .95), "P99ms": df22Pct(lat, .99), "WallMs": wall.Milliseconds(),
			"MBps": float64(useful) / wall.Seconds() / 1e6, "Useful": useful,
			"CPUms": (df22CPU() - cpu0).Milliseconds(), "AllocMB": float64(ms.TotalAlloc-alloc0) / 1e6}
		if rs != nil {
			d := remoteStatsDelta(rs.snapshot(), before)
			inBytes := net.bytesIn.Load() - in0
			v["Gets"], v["GetBytes"], v["NetRequests"], v["NetBytesIn"] = d.Gets, d.GetBytes, net.requests.Load()-req0, inBytes
			v["Overfetch"], v["GetsPerOp"] = float64(inBytes)/float64(max(1, useful)), float64(d.Gets)/float64(len(plan))
			v["PageHits"], v["PageMisses"], v["Evictions"], v["PrefetchPages"] = d.PageHits, d.PageMisses, d.Evictions, d.PrefetchPages
			net.set(0, 0)
		}
		s.Close()
		rec.add(t, cell, v)
	}
}

// TestDF23BenchDiskCache (opt-in: ZEROS3_DF23_DISK=1) runs one read workload
// twice over a store offloaded through the simulated network, with a process
// restart (fresh remote store: empty memory cache) between the passes:
//
//	none    no page cache at all (every read is exact ranged GETs)
//	memory  the DF22 memory page cache only
//	disk    memory page cache plus the DF23 disk cache
//
// The workload is Zipf(1.2) 64 KiB ranges over the objects plus whole reads of
// the three hottest objects.
func TestDF23BenchDiskCache(t *testing.T) {
	if os.Getenv("ZEROS3_DF23_DISK") != "1" {
		t.Skip("set ZEROS3_DF23_DISK=1")
	}
	set := cmpOr(os.Getenv("ZEROS3_DF22_SET"), "synthetic")
	rec := openDF22Receipts(t)
	nv := cmpOr(os.Getenv("ZEROS3_DF22_NETS"), "50:100")
	var rttMS, mbit int
	fmt.Sscanf(nv, "%d:%d", &rttMS, &mbit)
	for _, sc := range []string{"none", "memory", "disk"} {
		if rec.have[fmt.Sprintf("disk/%s/%s/%s/restart", set, nv, sc)] {
			continue
		}
		t.Run(sc, func(t *testing.T) {
			dir, objs, net, _ := df22Fixture(t, set)
			oldMem, oldDisk := remoteCacheBytes, remoteDiskCacheBytes
			t.Cleanup(func() { remoteCacheBytes, remoteDiskCacheBytes = oldMem, oldDisk })
			remoteCacheBytes, remoteDiskCacheBytes = 64<<20, 0
			switch sc {
			case "none":
				remoteCacheBytes = 0
			case "disk":
				remoteDiskCacheBytes = 1 << 30
			}
			rng := mrand.New(mrand.NewSource(23))
			zipf := mrand.NewZipf(rng, 1.2, 1, uint64(len(objs)-1))
			type sample struct {
				key    string
				lo, hi int64
			}
			var plan []sample
			for range 200 {
				o := objs[zipf.Uint64()]
				lo := rng.Int63n(max(1, o.size/(64<<10))) * (64 << 10)
				plan = append(plan, sample{o.key, lo, lo + 64<<10 - 1})
			}
			for i := range min(3, len(objs)) {
				plan = append(plan, sample{objs[i].key, 0, objs[i].size - 1})
			}
			for _, pass := range []string{"cold", "restart"} {
				if v, ok := remoteStores.LoadAndDelete(filepath.Clean(dir)); ok {
					v.(*remoteStore).disk.close()
				}
				df23ResetCaches(dir)
				s, err := OpenStore(dir)
				if err != nil {
					t.Fatal(err)
				}
				rs, _ := remoteStoreFor(dir)
				net.set(time.Duration(rttMS)*time.Millisecond, mbit)
				before, in0 := rs.snapshot(), net.bytesIn.Load()
				cpu0, t0 := df22CPU(), time.Now()
				var lat []time.Duration
				var useful int64
				for _, p := range plan {
					st := time.Now()
					n, err := df22ReadRange(s, p.key, p.lo, p.hi)
					if err != nil {
						t.Fatal(err)
					}
					lat = append(lat, time.Since(st))
					useful += n
				}
				wall := time.Since(t0)
				net.set(0, 0)
				d := remoteStatsDelta(rs.snapshot(), before)
				s.Close()
				rec.add(t, fmt.Sprintf("disk/%s/%s/%s/%s", set, nv, sc, pass), map[string]any{"Set": set, "Net": nv, "Scenario": sc, "Pass": pass,
					"N": len(plan), "P50ms": df22Pct(lat, .5), "P95ms": df22Pct(lat, .95), "P99ms": df22Pct(lat, .99), "WallMs": wall.Milliseconds(),
					"Useful": useful, "Gets": d.Gets, "GetBytes": d.GetBytes, "NetBytesIn": net.bytesIn.Load() - in0,
					"DiskHits": d.DiskHits, "DiskWrites": d.DiskWrites, "DiskCorrupt": d.DiskCorrupt, "DiskEvictions": d.DiskEvictions,
					"DiskBytes": d.DiskBytes, "DiskReadBytes": d.DiskHits * remotePageBytes, "DiskWriteBytes": d.DiskWrites * remotePageBytes,
					"PageHits": d.PageHits, "PageMisses": d.PageMisses, "CPUms": (df22CPU() - cpu0).Milliseconds()})
			}
		})
	}
}
