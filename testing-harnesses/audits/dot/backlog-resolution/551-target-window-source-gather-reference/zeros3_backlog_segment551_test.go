package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

type seg551Read struct{ baseCalls, baseBytes, fetchedCalls, fetchedBytes, maxRefs atomic.Int64 }

func seg551Body(s *Store, sm *servedManifest, seg []byte, as, bs [32]byte, size int64, stats *seg551Read, window int64, block int64) (io.ReadCloser, error) {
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
		type ref struct{ src, dst, n int64 }
		target := make([]byte, window)
		source := make([]byte, 0, block)
		refs := make([]ref, 0, 1024)
		for off := int64(0); off < size && err == nil; off += window {
			end := min(off+window, size)
			cursor := int64(0)
			refs = refs[:0]
			e := h.walk(0, off, end, jhMaxSteps, func(lit []byte, pos, n int64) {
				if err != nil {
					return
				}
				if lit != nil {
					if cursor+int64(len(lit)) > end-off {
						err = io.ErrShortBuffer
						return
					}
					copy(target[cursor:], lit)
					cursor += int64(len(lit))
					return
				}
				if n < 0 || n > end-off-cursor || pos < 0 || pos > sm.man.TotalLength || n > sm.man.TotalLength-pos {
					err = io.ErrUnexpectedEOF
					return
				}
				stats.baseCalls.Add(1)
				stats.baseBytes.Add(n)
				for n > 0 {
					step := min(n, block-pos%block)
					refs = append(refs, ref{pos, cursor, step})
					pos += step
					cursor += step
					n -= step
				}
			})
			if e != nil && err == nil {
				err = e
			}
			if err != nil {
				break
			}
			if cursor != end-off {
				err = io.ErrUnexpectedEOF
				break
			}
			if int64(len(refs)) > stats.maxRefs.Load() {
				stats.maxRefs.Store(int64(len(refs)))
			}
			slices.SortFunc(refs, func(a, b ref) int { return cmp.Or(cmp.Compare(a.src, b.src), cmp.Compare(a.dst, b.dst)) })
			for i := 0; i < len(refs) && err == nil; {
				start := refs[i].src / block * block
				final := min(start+block, sm.man.TotalLength)
				source = source[:0]
				e := s.eachServed(sm, start, final, func(p []byte) { source = append(source, p...) })
				if e != nil {
					err = e
					break
				}
				if int64(len(source)) != final-start {
					err = io.ErrUnexpectedEOF
					break
				}
				stats.fetchedCalls.Add(1)
				stats.fetchedBytes.Add(final - start)
				for i < len(refs) && refs[i].src < final {
					r := refs[i]
					copy(target[r.dst:r.dst+r.n], source[r.src-start:r.src-start+r.n])
					i++
				}
			}
			if err == nil {
				write(target[:end-off])
			}
		}
		pw.CloseWithError(err)
	}()
	return pr, nil
}
func TestBacklogSegment551(t *testing.T) {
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
				name          string
				delta         bool
				window, block int64
			}{
				{"full", false, 0, 0}, {"256KiB-64KiB", true, 256 << 10, 64 << 10}, {"1MiB-64KiB", true, 1 << 20, 64 << 10}, {"1MiB-256KiB", true, 1 << 20, 256 << 10},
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
					var stats seg551Read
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
						rd, e := seg551Body(s, sm, seg, as, bs, int64(len(b)), &stats, arm.window, arm.block)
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
					t.Logf("family=%s arm=%s reference_input=%d actual_target=%d base_proof_bytes=%d base_copy_calls=%d base_copy_logical=%d fetched_calls=%d fetched_bytes=%d max_refs=%d allocation=%d receiveCPU=%s wall=%s durable_exact=2", c.name, arm.name, sourceBytes, len(b), int64(btoi(delta))*int64(len(a)), stats.baseCalls.Load(), stats.baseBytes.Load(), stats.fetchedCalls.Load(), stats.fetchedBytes.Load(), stats.maxRefs.Load(), end.TotalAlloc-start.TotalAlloc, spent, wall)
				})
			}
		})
	}
}
