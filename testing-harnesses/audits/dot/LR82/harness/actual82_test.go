package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestLR82AuthenticTrace(t *testing.T) {
	g1CDCSpecific(t, "layout")
	seg, disk, mem := smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes
	smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = false, 64<<20, 1<<20
	t.Cleanup(func() { smallObjectSegments, remoteDiskCacheBytes, remoteCacheBytes = seg, disk, mem })
	r := newDF22Remote(t)
	remoteDiskCacheBytes = 64 << 20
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
}
