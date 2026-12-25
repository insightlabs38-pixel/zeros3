package main

import (
	"bufio"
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

type seg559Read struct{ baseCalls, baseBytes, spillReads, spillBytes, spillWritten, outputCalls, outputBytes atomic.Int64 }

type seg559Writer struct {
	out   io.Writer
	stats *seg559Read
}

func (w seg559Writer) Write(p []byte) (int, error) {
	n, e := w.out.Write(p)
	w.stats.outputCalls.Add(1)
	w.stats.outputBytes.Add(int64(n))
	return n, e
}
func seg559Body(s *Store, sm *servedManifest, seg []byte, as, bs [32]byte, size int64, stats *seg559Read, spillDir string, buffered bool) (io.ReadCloser, error) {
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
	var spill *os.File
	var spillErr error
	if spillDir != "" {
		spill, e = os.CreateTemp(spillDir, "verified-base-*")
		if e != nil {
			return nil, e
		}
	}
	cleanup := func() {
		if spill != nil {
			name := spill.Name()
			spill.Close()
			os.Remove(name)
		}
	}
	e = s.eachServed(sm, 0, sm.man.TotalLength, func(p []byte) {
		check.Write(p)
		if spill != nil && spillErr == nil {
			n, er := spill.Write(p)
			stats.spillWritten.Add(int64(n))
			if er != nil {
				spillErr = er
			} else if n != len(p) {
				spillErr = io.ErrShortWrite
			}
		}
	})
	if e != nil || spillErr != nil || !bytes.Equal(check.Sum(nil), as[:]) {
		cleanup()
		return nil, fmt.Errorf("independent native base proof failed: %v / %v", e, spillErr)
	}
	if spill != nil && stats.spillWritten.Load() != sm.man.TotalLength {
		cleanup()
		return nil, io.ErrUnexpectedEOF
	}

	pr, pw := io.Pipe()
	go func() {
		defer cleanup()
		var err error
		var dest io.Writer = seg559Writer{pw, stats}
		var bw *bufio.Writer
		if buffered {
			bw = bufio.NewWriterSize(dest, 64<<10)
			dest = bw
		}
		var scratch []byte
		if spill != nil {
			scratch = make([]byte, 64<<10)
		}
		write := func(b []byte) {
			if err != nil {
				return
			}
			n, e := dest.Write(b)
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
				if spill == nil {
					e = s.eachServed(sm, off, off+n, write)
				} else {
					for n > 0 && err == nil {
						count := min(n, int64(len(scratch)))
						b := scratch[:count]
						got, er := spill.ReadAt(b, off)
						stats.spillReads.Add(1)
						stats.spillBytes.Add(int64(got))
						if int64(got) != count {
							e = io.ErrUnexpectedEOF
							break
						}
						if er != nil && er != io.EOF {
							e = er
							break
						}
						write(b)
						off += count
						n -= count
					}
				}
				if e != nil && err == nil {
					err = e
				}
			})
			if e != nil && err == nil {
				err = e
			}
		}
		if err == nil && bw != nil {
			err = bw.Flush()
		}
		pw.CloseWithError(err)
	}()
	return pr, nil
}
func TestBacklogSegment559(t *testing.T) {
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
				name, spool     string
				delta, buffered bool
			}{
				{"full", "", false, false}, {"direct", "", true, false}, {"direct-buffered", "", true, true}, {"spool-tmpfs", "tmpfs", true, false}, {"spool-tmpfs-buffered", "tmpfs", true, true}, {"spool-extfs-buffered", "extfs", true, true},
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
					var stats seg559Read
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
						spool := ""
						if arm.spool == "tmpfs" {
							spool = t.TempDir()
						} else if arm.spool == "extfs" {
							spool = filepath.Join(root, "segment559-spool")
							if e = os.MkdirAll(spool, 0700); e != nil {
								t.Fatal(e)
							}
						}
						rd, e := seg559Body(s, sm, seg, as, bs, int64(len(b)), &stats, spool, arm.buffered)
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
					t.Logf("family=%s arm=%s reference_input=%d actual_target=%d base_proof_bytes=%d base_copy_calls=%d base_copy_logical=%d spill_written=%d spill_read_calls=%d spill_read_bytes=%d actual_pipe_writes=%d actual_pipe_bytes=%d allocation=%d receiveCPU=%s wall=%s durable_exact=2", c.name, arm.name, sourceBytes, len(b), int64(btoi(delta))*int64(len(a)), stats.baseCalls.Load(), stats.baseBytes.Load(), stats.spillWritten.Load(), stats.spillReads.Load(), stats.spillBytes.Load(), stats.outputCalls.Load(), stats.outputBytes.Load(), end.TotalAlloc-start.TotalAlloc, spent, wall)
				})
			}
		})
	}
}
