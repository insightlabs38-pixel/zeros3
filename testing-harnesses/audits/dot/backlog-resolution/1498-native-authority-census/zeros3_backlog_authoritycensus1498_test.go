package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogAuthorityCensus1498(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	for _, distinct := range []int{16, 256, 2048} {
		t.Run(fmt.Sprint(distinct), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			original := func(i int) []byte {
				off := (i * 97119) % (len(raw) - 4096)
				d := append([]byte(nil), raw[off:off+4096]...)
				binary.LittleEndian.PutUint64(d, uint64(i))
				return d
			}
			keys := func(i int) string { return fmt.Sprintf("k%04d", i) }
			ps := s.newAuthProofSet()
			for i := 0; i < distinct; i++ {
				b := original(i)
				ent, e := s.PutObject("b", keys(i), b, "", nil)
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				pcs, e := chunkPieces(m)
				if e != nil {
					t.Fatal(e)
				}
				r := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormPin, Pieces: pcs}
				if _, _, e = ps.prove(context.Background(), r, nil, 0, nil); e != nil {
					t.Fatal(e)
				}
				if e = s.authPublish(r); e != nil {
					t.Fatal(e)
				}
			}
			ps.close()
			for i := distinct; i < 2048; i++ {
				_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: keys(i % distinct), DstBucket: "b", DstKey: keys(i)})
				if e != nil {
					t.Fatal(e)
				}
			}
			for _, hint := range []bool{false, true} {
				var dm map[string]bool
				if hint {
					dm = map[string]bool{}
					for i := 0; i < distinct; i += 7 {
						h := sha256.Sum256(original(i))
						dm[fmt.Sprintf("%x", h)] = true
					}
				}
				want, e := s.stockDiscover1498(t.Context(), "b", dm, 1<<20)
				if e != nil {
					t.Fatal(e)
				}
				for rep := 0; rep < 6; rep++ {
					for _, cand := range []bool{rep%2 == 1, rep%2 == 0} {
						runtime.GC()
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						at := time.Now()
						var r authorityRepairDiscovery
						if cand {
							r, e = s.discoverAuthorityRepair(t.Context(), "b", dm, 1<<20)
						} else {
							r, e = s.stockDiscover1498(t.Context(), "b", dm, 1<<20)
						}
						elapsed := time.Since(at)
						runtime.ReadMemStats(&m1)
						if e != nil || !reflect.DeepEqual(r, want) || r.roots != 2048 || r.records != distinct {
							t.Fatal("exact diagnostic", e, r.roots, r.records)
						}
						t.Logf("authoritycensus1498 distinct=%d hint=%t candidate=%t rep=%d roots=%d records=%d candidates=%d ms=%.3f alloc=%d", distinct, hint, cand, rep, r.roots, r.records, len(r.candidates), float64(elapsed.Microseconds())/1e3, m1.TotalAlloc-m0.TotalAlloc)
					}
				}
			}

			for i := 0; i < 2048; i += 31 {
				_, b, e := s.GetObject("b", keys(i))
				if e != nil || !bytes.Equal(b, original(i%distinct)) {
					t.Fatal("original body", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
