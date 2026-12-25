package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpuns968() int64 {
	var x syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &x) != nil {
		return 0
	}
	return x.Utime.Nano() + x.Stime.Nano()
}
func TestBacklogNSCompress968(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_968_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 8192
	key := func(i int) string { return fmt.Sprintf("family/%04d/item/%06d", i/128, i) }
	body := func(i, epoch int) []byte {
		off := (i%512*353 + epoch*7919) % (len(raw) - 128)
		return raw[off : off+128]
	}
	for ep := 0; ep < 3; ep++ {
		for i := 0; i < keys; i++ {
			if ep > 0 && i%8 != ep {
				continue
			}
			b := body(i, ep)
			d := s.beginOp()
			ing, err := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
			if err == nil {
				_, err = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
			}
			d()
			if err != nil {
				t.Fatal(err)
			}
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	s.mu.Lock()
	g := s.ns.gen
	g.acquire()
	s.mu.Unlock()
	defer g.release()
	obj, hist := g.tables()
	for _, tab := range []*nsTable{obj, hist} {
		if tab.pages() == 0 {
			t.Logf("empty hist=%t", tab.hist)
			continue
		}
		type cached struct {
			raw, packed []byte
			digest      [32]byte
		}
		pages := make([]cached, tab.pages())
		for i := range pages {
			p, e := tab.readPage(i, nil)
			if e != nil {
				t.Fatal(e)
			}
			pages[i].raw = p
			pages[i].digest = sha256.Sum256(p)
		}
		for _, level := range []int{flate.BestSpeed, flate.DefaultCompression} {
			var rawBytes, compressedBytes, admitted int64
			var buf bytes.Buffer
			z, e := flate.NewWriter(&buf, level)
			if e != nil {
				t.Fatal(e)
			}
			cpu := cpuns968()
			at := time.Now()
			for i := range pages {
				p := &pages[i]
				rawBytes += int64(len(p.raw))
				buf.Reset()
				z.Reset(&buf)
				if _, e = z.Write(p.raw); e != nil {
					t.Fatal(e)
				}
				if e = z.Close(); e != nil {
					t.Fatal(e)
				}
				if buf.Len()+16 < len(p.raw) {
					p.packed = bytes.Clone(buf.Bytes())
					admitted++
				} else {
					p.packed = nil
				}
				if p.packed != nil {
					compressedBytes += int64(len(p.packed) + 16)
				} else {
					compressedBytes += int64(len(p.raw))
				}
			}
			t.Logf("ns968 build hist=%t level=%d pages=%d admitted=%d raw=%d compressed=%d cpu_ns=%d wall=%s", tab.hist, level, len(pages), admitted, rawBytes, compressedBytes, cpuns968()-cpu, time.Since(at))
			for _, p := range pages {
				if p.packed == nil {
					continue
				}
				r := flate.NewReader(bytes.NewReader(p.packed))
				v, e := io.ReadAll(r)
				r.Close()
				if e != nil || !bytes.Equal(v, p.raw) {
					t.Fatal("exact compressed page", e)
				}
			}
			for trial := 0; trial < 5; trial++ {
				for k := 0; k < 3; k++ {
					mode := (trial + k) % 3
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					scratch := make([]byte, 0, nsMaxPage)
					var rd bytes.Reader
					zrd := flate.NewReader(&rd)
					reset := zrd.(flate.Resetter)
					startCPU := cpuns968()
					start := time.Now()
					var complete [32]byte
					for j := 0; j < 2048; j++ {
						i := (j*317 + trial*13) % len(pages)
						p := pages[i]
						var v []byte
						switch mode {
						case 0:
							v = p.raw
						case 1:
							if p.packed == nil {
								v = p.raw
							} else {
								rd.Reset(p.packed)
								if e := reset.Reset(&rd, nil); e != nil {
									t.Fatal(e)
								}
								v = scratch[:len(p.raw)]
								if _, e := io.ReadFull(zrd, v); e != nil {
									t.Fatal(e)
								}
								var tail [1]byte
								if n, e := zrd.Read(tail[:]); n != 0 || e != io.EOF {
									t.Fatal("decode extent", n, e)
								}
							}
						case 2:
							var e error
							v, e = tab.readPage(i, scratch)
							if e != nil {
								t.Fatal(e)
							}
						}
						// Identical complete-byte hash work on all paths prevents dead-code
						// elimination and checks the actual returned unmodified page.
						d := sha256.Sum256(v)
						if d != p.digest {
							t.Fatal("page content", i)
						}
						for x := range complete {
							complete[x] ^= d[x]
						}
					}
					zrd.Close()
					elapsed := time.Since(start)
					cpu := cpuns968() - startCPU
					runtime.ReadMemStats(&b)
					t.Logf("ns968 retrieve hist=%t level=%d trial=%d mode=%d gets=2048 cpu_ns=%d wall=%s alloc=%d checksum=%x", tab.hist, level, trial, mode, cpu, elapsed, b.TotalAlloc-a.TotalAlloc, complete)
				}
			}
		}
	}
}
