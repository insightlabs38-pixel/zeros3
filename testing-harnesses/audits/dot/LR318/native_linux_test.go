package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

func TestLR318NativeScanAdmission(t *testing.T) {
	useProductionLayout(t)
	old := remoteCacheBytes
	remoteCacheBytes = 256 << 10
	defer func() { remoteCacheBytes = old; lr318BypassSeedDisk = false }()
	for _, disk := range []int64{4 << 20, 16 << 20, 96 << 20} {
		t.Run(fmt.Sprint(disk>>20), func(t *testing.T) {
			remote := newDF22Remote(t)
			remoteDiskCacheBytes = disk
			root, bodies := df22Store(t, 32, 1_200_000)
			s := df23Offload(t, root, remote, "")
			defer func() { s.Close() }()
			keys := slices.Sorted(func(yield func(string) bool) {
				for k := range bodies {
					if !yield(k) {
						return
					}
				}
			})
			keys = keys[:2]
			demand := func(s *Store) {
				for _, k := range keys {
					want := bodies[k]
					_, sm, e := s.headServed("b", k)
					mustOK(t, e)
					for _, offset := range []int64{16384, 612288, 1048576} {
						rd := s.openServedReader(sm, byteRange{offset, offset + 4095})
						var data []byte
						for {
							piece, err := rd.next()
							if err == io.EOF {
								break
							}
							if err != nil {
								rd.close()
								t.Fatal(err)
							}
							data = append(data, piece...)
						}
						rd.close()
						if !bytes.Equal(data, want[offset:offset+4096]) {
							t.Fatalf("native range mismatch %s at %d", k, offset)
						}
					}
				}
			}
			lr318BypassSeedDisk = os.Getenv("LR318_BYPASS") == "1"
			demand(s)
			s.Close()
			var r *remoteStore
			s, r = df23Restart(t, root)
			base := r.snapshot()
			start := time.Now()
			v, e := s.Verify(true)
			mustOK(t, e)
			age := time.Since(start)
			post := r.snapshot()
			if !v.OK() || post.GetBytes <= base.GetBytes {
				t.Fatalf("native proof failed: %+v", v)
			}
			s.Close()
			s, r = df23Restart(t, root)
			defer s.Close()
			start = time.Now()
			demand(s)
			elapsed := time.Since(start)
			demandStats := r.snapshot()
			t.Logf("LR318 disk=%d bypass=%t proofNS=%d proofGET=%d proofBytes=%d writes=%d evicts=%d warmNS=%d warmGET=%d warmBytes=%d hits=%d exact=true",
				disk, lr318BypassSeedDisk, age.Nanoseconds(), post.Gets-base.Gets, post.GetBytes-base.GetBytes, post.DiskWrites-base.DiskWrites, post.DiskEvictions-base.DiskEvictions,
				elapsed.Nanoseconds(), demandStats.Gets, demandStats.GetBytes, demandStats.DiskHits)
		})
	}
}
