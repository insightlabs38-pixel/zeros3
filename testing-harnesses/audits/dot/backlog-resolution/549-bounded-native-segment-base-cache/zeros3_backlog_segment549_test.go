package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type seg549Read struct{ baseCalls, baseBytes, fetchedBytes, fetchedCalls atomic.Int64 }

func seg549Body(s *Store, sm *servedManifest, seg []byte, as, bs [32]byte, size int64, stats *seg549Read, block int64, slots int) (io.ReadCloser, error) {
	h, e := hsOpenStack(hsBytes(seg), int64(len(seg)))
	if e != nil {
		return nil, e
	}
	if h.seg[0].parent != (xdBaseRef{as, sm.man.TotalLength}) || h.seg[len(h.seg)-1].self != (xdBaseRef{bs, size}) {
		return nil, fmt.Errorf("expected base/target identity")
	}
	// Full prior base identity verified using the ordinary native reader
	// before any target staging. Commit receives its own full target proof.
	check := sha256.New()
	e = s.eachServed(sm, 0, sm.man.TotalLength, func(p []byte) { check.Write(p) })
	if e != nil || !bytes.Equal(check.Sum(nil), as[:]) {
		return nil, fmt.Errorf("independent base proof failed: %v", e)
	}
	pr, pw := io.Pipe()
	type entry struct {
		id   int64
		data []byte
		age  uint64
	}
	entries := make([]entry, slots)
	for i := range entries {
		entries[i].id = -1
	}
	var clock uint64
	cached := func(off, n int64, write func([]byte)) error {
		for n > 0 {
			id := off / block
			at := id * block
			count := min(block, sm.man.TotalLength-at)
			if count <= 0 {
				return fmt.Errorf("base copy outside valid source")
			}
			clock++
			found, oldest := -1, 0
			for j := range entries {
				if entries[j].id == id {
					found = j
					break
				}
				if entries[j].id < 0 || entries[j].age < entries[oldest].age {
					oldest = j
				}
			}
			if found < 0 {
				found = oldest
				ent := &entries[found]
				ent.id = -1
				if int64(cap(ent.data)) < count {
					ent.data = make([]byte, 0, count)
				}
				ent.data = ent.data[:0]
				e := s.eachServed(sm, at, at+count, func(p []byte) { ent.data = append(ent.data, p...) })
				if e != nil {
					return e
				}
				if int64(len(ent.data)) != count {
					return io.ErrUnexpectedEOF
				}
				ent.id = id
				stats.fetchedCalls.Add(1)
				stats.fetchedBytes.Add(count)
			}
			ent := &entries[found]
			ent.age = clock
			step := min(n, count-(off-at))
			if step <= 0 {
				return io.ErrUnexpectedEOF
			}
			write(ent.data[off-at : off-at+step])
			n -= step
			off += step
		}
		return nil
	}
	go func() {
		var err error
		write := func(b []byte) {
			if err != nil {
				return
			}
			n, e := pw.Write(b)
			if e != nil {
				err = e
			} else if n != len(b) {
				err = io.ErrShortWrite
			}
		}
		for off := int64(0); off < size && err == nil; off += 1 << 20 {
			end := min(off+1<<20, size)
			e := h.walk(0, off, end, jhMaxSteps, func(lit []byte, off, n int64) {
				if err != nil {
					return
				}
				if lit != nil {
					write(lit)
					return
				}
				stats.baseCalls.Add(1)
				stats.baseBytes.Add(n)
				var e error
				if block == 0 {
					stats.fetchedCalls.Add(1)
					stats.fetchedBytes.Add(n)
					e = s.eachServed(sm, off, off+n, write)
				} else {
					e = cached(off, n, write)
				}
				if e != nil && err == nil {
					err = e
				}
			})
			if e != nil && err == nil {
				err = e
			}
		}
		pw.CloseWithError(err)
	}()
	return pr, nil
}
func TestBacklogSegment549(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, c := range []struct {
		name, a, b, member string
		gz                 bool
	}{
		{"Go", filepath.Join(root, "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"), filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"), "", false},
		{"ELF", filepath.Join(root, "elf116-corpus/rg-15.0.0.elf"), filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"), "", false},
		{"TS-tsc", filepath.Join("/tmp/zs-ts528-corpus", "4.3.2.tgz"), filepath.Join("/tmp/zs-ts528-corpus", "4.3.3.tgz"), "package/lib/tsc.js", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			get := func(p string) []byte {
				if c.gz {
					return seg541Gzip(t, p, c.member)
				}
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			a, b := get(c.a), get(c.b)
			as, bs := sha256.Sum256(a), sha256.Sum256(b)
			x, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
			if e != nil {
				t.Fatal(e)
			}
			seg := hsEncode(xdBaseRef{as, int64(len(a))}, xdBaseRef{bs, int64(len(b))}, x.Match(b), func(p []byte) (byte, []byte) { return jhPack(p, false) })
			if len(seg) == 0 {
				t.Fatal("native segment unavailable")
			}
			for _, arm := range []struct {
				name  string
				delta bool
				block int64
				slots int
			}{
				{"full", false, 0, 0}, {"direct", true, 0, 0}, {"64KiB-x8", true, 64 << 10, 8}, {"256KiB-x4", true, 256 << 10, 4}, {"1MiB-x2", true, 1 << 20, 2},
			} {
				delta := arm.delta
				t.Run(arm.name, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					commit := func(k string, r io.Reader, n int64, sum [32]byte) {
						done := s.beginOp()
						defer done()
						ing, e := s.ingestStream(r, true, ingestOptions{size: n, sink: looseSink{s.newCASBatch()}})
						if e != nil {
							t.Fatal(e)
						}
						if ing.size != n || ing.objSHA256 != sum {
							t.Fatal("native staged target identity mismatch")
						}
						if _, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{}); e != nil {
							t.Fatal(e)
						}
					}
					commit("prior", bytes.NewReader(a), int64(len(a)), as)
					if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
						t.Fatal(e)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					var r io.Reader = bytes.NewReader(b)
					var stats seg549Read
					runtime.GC()
					var start, end runtime.MemStats
					runtime.ReadMemStats(&start)
					cpu, at := heat93CPU(), time.Now()
					sourceBytes := len(b)
					if delta {
						_, sm, e := s.headServed("b", "prior")
						if e != nil {
							t.Fatal(e)
						}
						rd, e := seg549Body(s, sm, seg, as, bs, int64(len(b)), &stats, arm.block, arm.slots)
						if e != nil {
							t.Fatal(e)
						}
						defer rd.Close()
						r = rd
						sourceBytes = len(seg)
					}
					commit("target", r, int64(len(b)), bs)
					wall, spent := time.Since(at), heat93CPU()-cpu
					runtime.ReadMemStats(&end)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					for k, want := range map[string][]byte{"prior": a, "target": b} {
						ent, m, e := s.headServed("b", k)
						if e != nil || ent.size != int64(len(want)) {
							t.Fatal(k, e)
						}
						got, e := s.readServedRange(m, 0, ent.size)
						if e != nil || !bytes.Equal(got, want) {
							t.Fatal("exact durable content", k, e)
						}
					}
					v, e := s.Verify(true)
					if e != nil || !v.OK() {
						t.Fatal("native deep", e, v.Issues)
					}
					t.Logf("family=%s arm=%s reference_input=%d actual_target=%d base_proof_bytes=%d base_copy_calls=%d base_copy_logical=%d native_fetch_calls=%d native_fetch_bytes=%d allocation=%d receiveCPU=%s wall=%s durable_exact=2", c.name, arm.name, sourceBytes, len(b), int64(btoi(delta))*int64(len(a)), stats.baseCalls.Load(), stats.baseBytes.Load(), stats.fetchedCalls.Load(), stats.fetchedBytes.Load(), end.TotalAlloc-start.TotalAlloc, spent, wall)
				})
			}
		})
	}
}
