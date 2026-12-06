package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
 "strconv"
 "path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMA134Native(t *testing.T) {
 mib,err:=strconv.Atoi(os.Getenv("MA134_DISK_MIB"));if err!=nil||mib<1{t.Fatal("set MA134_DISK_MIB")}
 region,err:=strconv.Atoi(os.Getenv("MA134_REGION_PAGES"));if err!=nil||region<0{t.Fatal("set MA134_REGION_PAGES")}

	g1CDCSpecific(t, "layout")
	seg, disk, mem := smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes
	smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = false, int64(mib)<<20, 1<<20
	t.Cleanup(func() { smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = seg, disk, mem })
	r := newDF22Remote(t)
	remoteDiskCacheBytes = int64(mib) << 20
	objs := map[string][]byte{
		"generated/text":  b5Text(998, 4<<20),
		"generated/mixed": append(b5Text(122, 3<<20), genRandomBytes(123, 3<<20)...),
		"generated/raw":   genRandomBytes(17, 4<<20),
	}
	for _, spec := range strings.Split(os.Getenv("LR80_INPUTS"), ":") {
		if spec == "" {
			continue
		}
		k, p, ok := strings.Cut(spec, "=")
		if !ok {
			t.Fatal(spec)
		}
		d, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if len(d) > 8<<20 {
			d = d[:8<<20]
		}
		objs[k] = d
	}
	dir := df23Native(t, objs)
	s := df23Offload(t, dir, r, "")
	defer s.Close()
 rs0,e:=remoteStoreFor(s.root);if e!=nil||rs0.disk==nil{t.Fatal("disk fixture unavailable",e)}
 rs0.disk.regionPages=int64(region)
 snapshot:=rs0.snapshot()

	keys := []string{}
	for key := range objs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	q := 0
	rng := rand.New(rand.NewPCG(424, 780))
	for _, key := range keys {
		for _, width := range []int64{4096, 65536, 262144, 1048576, 3145728} {
			data := objs[key]
			if int64(len(data)) < width {
				continue
			}
			rs, e := remoteStoreFor(s.root)
			if e != nil {
				t.Fatal(e)
			}
			before := rs.snapshot()
			for rep := 0; rep < 12; rep++ {
				var off int64
				if rep < 8 {
					off = rng.Int64N(int64(len(data)) - width + 1)
				} else {
					off = int64(rep-8) * ((int64(len(data)) - width) / 4)
				}
				q++
				_, _, got, e := s.GetObjectRange("b", key, byteRange{off, off + width - 1})
				if e != nil || !bytes.Equal(got, data[off:off+width]) {
					t.Fatalf("%s %d+%d: %v", key, off, width, e)
				}
				fmt.Printf("Q80\t%d\t%s\t%d\t%d\n", q, key, off, width)
			}
			for start := time.Now(); rs.ahead.Load() != 0; {
				if time.Since(start) > 2*time.Second {
					t.Fatal("prefetch did not settle")
				}
				time.Sleep(time.Millisecond)
			}
			after := remoteStatsDelta(rs.snapshot(), before)
			fmt.Printf("NET80\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\n", os.Getenv("LR80_POLICY"), key, width, after.Gets, after.GetBytes, after.PrefetchPages, after.PageHits, after.PageMisses)
		}
	}
 final:=remoteStatsDelta(rs0.snapshot(),snapshot)
 dirEntries,e:=os.ReadDir(rs0.disk.dir);if e!=nil{t.Fatal(e)}
 allocated:=int64(0);files:=0
 for _,entry:=range dirEntries{if strings.HasSuffix(entry.Name(),".rpc"){allocated+=allocatedBytes(filepath.Join(rs0.disk.dir,entry.Name()));files++}}
 rs0.disk.mu.Lock(); open:=rs0.disk.open;rs0.disk.mu.Unlock()
 fmt.Printf("NATIVE134\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",mib,region,q,final.Gets,final.GetBytes,final.DiskHits,final.DiskWrites,final.DiskEvictions,files,open,allocated)

}
