package main

import (
	"fmt"
	mrand "math/rand"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestMA134HeldOut(t *testing.T) {
	mib, e := strconv.Atoi(os.Getenv("MA134_DISK_MIB"))
	if e != nil || mib < 1 {
		t.Fatal("set MA134_DISK_MIB")
	}
	region, e := strconv.Atoi(os.Getenv("MA134_REGION_PAGES"))
	if e != nil || region < 0 {
		t.Fatal("set MA134_REGION_PAGES")
	}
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
			remoteCacheBytes, remoteDiskCacheBytes = 1<<20, 0
			switch sc {
			case "none":
				remoteCacheBytes = 0
			case "disk":
				remoteDiskCacheBytes = int64(mib) << 20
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
				if rs.disk != nil {
					rs.disk.regionPages = int64(region)
				}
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
