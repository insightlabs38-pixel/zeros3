package main

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
	"time"
)

type query148 struct {
	id                     [32]byte
	loc                    packLoc
	body                   *remoteBody
	lo, hi, wantLo, wantHi int64
}

func TestMA148RemotePlan(t *testing.T) {
	for _, codec := range []byte{packCodecBlocked, packCodecNative} {
		t.Run(fmt.Sprintf("codec-%d", codec), func(t *testing.T) {
			rem := newDF22Remote(t)
			var s *Store
			if codec == packCodecBlocked {
				root := t.TempDir()
				tmp, e := OpenStore(root)
				mustOK(t, e)
				for i := 0; i < 3; i++ {
					native147Fixture(t, tmp, tierCold, 256<<10, 12, true, 80000+i*10000, 8)
				}
				mustOK(t, tmp.Close())
				s = df23Offload(t, root, rem, "")
			} else {
				prev := smallObjectSegments
				smallObjectSegments = false
				defer func() { smallObjectSegments = prev }()
				dir := df23Native(t, map[string][]byte{"a": b5Text(48, 3<<20), "b": b5Text(52, 2<<20)})
				s = df23Offload(t, dir, rem, "")
			}
			defer s.Close()
			st := s.packSnap()
			rs, e := remoteStoreFor(s.root)
			mustOK(t, e)
			var qs []query148
			for j, p := range st.packs {
				body := remoteBodyAt(p.path)
				if body == nil {
					continue
				}
				index := body.readIndex(p.path)
				if index == nil {
					continue
				}
				_, entries, e := loadPackFile(p.path)
				mustOK(t, e)
				for _, v := range entries {
					if v.codec != codec {
						continue
					}
					loc, ok := st.lookup(v.sha)
					if !ok || int(loc.pack) != j {
						continue
					}
					row, ok := index.find(loc.off)
					if !ok {
						continue
					}
					b, e := parsePackBlocksCodec(loc.codec, row.data, int(loc.stored), loc.logical)
					mustOK(t, e)
					for x := 0; x < 8; x++ {
						lo := int64(loc.logical) * int64(x) / 8
						hi := min(lo+4096, int64(loc.logical))
						k, l := lo>>b.log, (hi-1)>>b.log
						qs = append(qs, query148{v.sha, loc, body, lo, hi, int64(loc.off) + int64(b.offs[k]), int64(loc.off) + int64(b.offs[l]) + int64(b.lens[l]&^packBlockRaw)})
					}
				}
			}
			if len(qs) < 16 {
				t.Fatal("remote table fixture too small", len(qs))
			}
			for i, q := range qs {
				lo, hi, ok := st.remoteSpanRange(q.loc, q.body, q.lo, q.hi)
				if !ok || lo != q.wantLo || hi != q.wantHi {
					t.Fatal("planner differs", i, lo, hi, q)
				}
				if i%13 == 0 {
					part, off, e := st.readRemoteSpan(q.id, q.loc, q.body, q.lo, q.hi-q.lo, nil)
					mustOK(t, e)
					exact, e := s.casRead(q.id)
					mustOK(t, e)
					if off > q.lo || off+int64(len(part)) < q.hi || !bytes.Equal(part[q.lo-off:q.hi-off], exact[q.lo:q.hi]) {
						t.Fatal("range output not exact", i)
					}
				}
			}
			for repeat := 0; repeat < 8; repeat++ {
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				pre := rs.snapshot()
				t0 := time.Now()
				for pass := 0; pass < 45; pass++ {
					for _, q := range qs {
						lo, hi, ok := st.remoteSpanRange(q.loc, q.body, q.lo, q.hi)
						if !ok || lo != q.wantLo || hi != q.wantHi {
							t.Fatal("measured range differs")
						}
					}
				}
				elapsed := time.Since(t0).Nanoseconds()
				aft := rs.snapshot()
				runtime.ReadMemStats(&b)
				if aft.Gets != pre.Gets || aft.GetBytes != pre.GetBytes {
					t.Fatal("range planning reached object server")
				}
				fmt.Printf("PLAN148\t%d\t%d\t%d\t%d\t%d\t%d\n", codec, repeat, 45*len(qs), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, elapsed)
			}
		})
	}
}
