package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeTranslationIndexedRead1850(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	old, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	now, e := os.ReadFile("/tmp/zs-base211/zeros3.go")
	ok(e)
	for _, n := range []int{64, 512, 1500} {
		for _, mode := range []string{"direct", "relative"} {
			if mode == "relative" && n == 1500 {
				continue
			}
			t.Run(fmt.Sprintf("%d/%s", n, mode), func(t *testing.T) {
				compress := func(src []byte) []byte {
					var b bytes.Buffer
					w := gzip.NewWriter(&b)
					for i := range n {
						at := (i * 509) % (len(src) - 512)
						_, e := w.Write(src[at : at+512])
						ok(e)
						ok(w.Flush())
					}
					ok(w.Close())
					return b.Bytes()
				}
				base, target := compress(old), compress(now)
				s, e := OpenStore(t.TempDir())
				ok(e)
				defer s.Close()
				b, e := s.newPackBuilder(tierHot, newCompressor(true), n*3)
				ok(e)
				defer b.Abort()
				records := map[[32]byte][]byte{}
				emit := func(p []byte) [32]byte {
					id := sha256.Sum256(p)
					if _, found := records[id]; !found {
						records[id] = bytes.Clone(p)
						b.Add(id, p)
					}
					return id
				}
				var parts []repMember
				for at := 0; at < len(base); at += 64 << 10 {
					p := base[at:min(at+(64<<10), len(base))]
					parts = append(parts, repMember{Role: repStored, SHA: emit(p), Size: int64(len(p))})
				}
				wire, _, stats, e := compileDeflateTranslation(t.Context(), base, target, mode, parts, emit)
				ok(e)
				root := emit(wire)
				path, entries, e := b.Finish()
				ok(e)
				_, verified, e := verifyPackFile(path)
				ok(e)
				if len(verified) != len(entries) {
					t.Fatal("native pack verify")
				}
				_, e = s.publishPack(tierHot, path, entries)
				ok(e)
				raw, e := s.casRead(root)
				ok(e)
				plan, e := parseDeflateTranslate(raw)
				ok(e)
				if len(plan.index.Frames) < n {
					t.Fatal("not actual many frames", len(plan.index.Frames), n)
				}
				for id, v := range records {
					p, e := s.casRead(id)
					ok(e)
					if !bytes.Equal(p, v) {
						t.Fatal("native CAS source")
					}
				}
				get := func(id [32]byte) ([]byte, error) {
					p, ok := records[id]
					if !ok {
						return nil, fmt.Errorf("missing")
					}
					return p, nil
				}
				check := func(start, ln int, fetch func([32]byte) ([]byte, error)) {
					t.Helper()
					a, x, e := plan.readContext(t.Context(), start, ln, len(raw), fetch)
					ok(e)
					b, y, e := plan.referenceIndexedRead1850(t.Context(), start, ln, len(raw), fetch)
					ok(e)
					if x != y || !bytes.Equal(a, b) || !bytes.Equal(a, target[start:start+ln]) {
						t.Fatal("native range mismatch", start, ln, x, y)
					}
				}
				check(0, len(target), s.casRead)
				check(0, 10, s.casRead)
				check(len(target)-8, 8, s.casRead)
				check(len(target)-1, 1, s.casRead)
				for i := range 32 {
					f := plan.index.Frames[(len(plan.index.Frames)-1)*i/31]
					at := plan.index.HeaderLen + f.End/8
					check(at, min(64, len(target)-at), s.casRead)
					check(at, 0, get)
				}
				type query struct{ at, n int }
				var queries []query
				for i := range 192 {
					ln := []int{1, 64, 4096}[i%3]
					ln = min(ln, len(target))
					at := (i * 104729) % (len(target) - ln + 1)
					queries = append(queries, query{at, ln})
				}
				for trial := range 4 {
					for arm := range 2 {
						stock := (trial+arm)%2 == 0
						runtime.GC()
						var a, z runtime.MemStats
						runtime.ReadMemStats(&a)
						st := time.Now()
						var work int64
						for _, q := range queries {
							var got []byte
							var x int64
							var e error
							if stock {
								got, x, e = plan.readContext(t.Context(), q.at, q.n, len(raw), get)
							} else {
								got, x, e = plan.referenceIndexedRead1850(t.Context(), q.at, q.n, len(raw), get)
							}
							ok(e)
							if !bytes.Equal(got, target[q.at:q.at+q.n]) {
								t.Fatal("warm exact")
							}
							work += x
						}
						elapsed := time.Since(st)
						runtime.ReadMemStats(&z)
						t.Logf("mode=%s logical=%d frames=%d native_translated=%d recipe=%d stock=%t trial=%d ns=%d alloc=%d work=%d", mode, len(target), len(plan.index.Frames), stats.PlannedBlocks, len(raw), stock, trial, elapsed.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, work)
					}
				}
			})
		}
	}
}
