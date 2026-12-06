package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type case125 struct {
	s    *Store
	m    *servedManifest
	body []byte
}

func pipeFixture125(t testing.TB, mode string) *case125 {
	t.Helper()
	root := t.TempDir()
	s := &Store{root: root, packTrace: &packTrace{}}
	t.Cleanup(s.fds.close)
	m := new(servedManifest)
	var bytesOut []byte
	var fw *flate.Writer
	var compressed bytes.Buffer
	var st packState
	if mode == "deflate" || mode == "fragment" {
		fw, _ = flate.NewWriter(&compressed, flate.BestSpeed)
	}
	sizes := []int{59, 64, 24}
	if mode == "fragment" {
		sizes = []int{17, 17, 17, 17}
	}
	chunkSize := 128 << 10
	if mode == "loose" {
		sizes = []int{100}
		chunkSize = 16 << 10
	}
	if mode == "raw" {
		sizes = []int{21, 37, 12}
	}
	i := 0
	for k, count := range sizes {
		var b *packBuilder
		if mode != "loose" {
			f, e := os.CreateTemp(root, "pipe125-*.pack")
			if e != nil {
				t.Fatal(e)
			}
			b = &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
			var h [packHeaderSize]byte
			putPackHeader(h[:])
			b.w.Write(h[:])
		}
		for range count {
			x := make([]byte, chunkSize)
			for j := range x {
				x[j] = byte((j*7 + j%211 + i) % 251)
			}
			binary.LittleEndian.PutUint64(x, uint64(i))
			digest := sha256.Sum256(x)
			i++
			if mode == "loose" {
				path := s.chunkPath(digest)
				if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(path, x, 0600); e != nil {
					t.Fatal(e)
				}
			} else if mode == "deflate" || mode == "fragment" {
				compressed.Reset()
				fw.Reset(&compressed)
				if _, e := fw.Write(x); e != nil {
					t.Fatal(e)
				}
				if e := fw.Close(); e != nil {
					t.Fatal(e)
				}
				b.addEncoded(digest, len(x), compressed.Bytes(), packCodecDeflate)
			} else {
				b.addEncoded(digest, len(x), x, packCodecRaw)
			}
			bytesOut = append(bytesOut, x...)
			m.ends = append(m.ends, int64(len(bytesOut)))
			m.sums = append(m.sums, digest[:]...)
		}
		if b != nil {
			path, rows, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			f, e := os.Stat(path)
			if e != nil {
				t.Fatal(e)
			}
			info := newPackInfo(fmt.Sprintf("pack-%d", k), path, f.Size(), rows)
			info.tier = tierHot
			old := s.packSnap()
			if k == 0 {
				old = &st
			}
			next, e := old.withPack(info, rows)
			if e != nil {
				t.Fatal(e)
			}
			s.packSt.Store(next)
		}
	}
	m.man.TotalLength = int64(len(bytesOut))
	return &case125{s, m, bytesOut}
}
func config125(t testing.TB, cap int64) {
	old, oldW, oldMin, oldS, oldRun := pipeInflightBytes, pipeWorkers, pipeMinRange, pipeStreamLimit, pipeRunMaxStored
	pipeInflightBytes, pipeWorkers, pipeMinRange, pipeStreamLimit, pipeRunMaxStored = cap, 3, 1, 1, 1<<20
	t.Cleanup(func() {
		pipeInflightBytes, pipeWorkers, pipeMinRange, pipeStreamLimit, pipeRunMaxStored = old, oldW, oldMin, oldS, oldRun
	})
}
func (f *case125) reader(t testing.TB, lo, hi int64) *pipeReader {
	t.Helper()
	p, ok := f.s.newStreamReader(f.m, byteRange{lo, hi}).(*pipeReader)
	if !ok {
		t.Fatal("expected pipelined reader")
	}
	return p
}
func take125(t testing.TB, f *case125, p *pipeReader, lo, hi int64, check bool) int64 {
	t.Helper()
	off := lo
	peak := p.inflight
	for {
		x, e := p.next()
		peak = max(peak, p.inflight)
		if e == io.EOF {
			break
		}
		if e != nil || off+int64(len(x)) > hi+1 || check && !bytes.Equal(x, f.body[off:off+int64(len(x))]) {
			t.Fatalf("stream at %d bytes=%d: %v", off, len(x), e)
		}
		off += int64(len(x))
	}
	if off != hi+1 || f.s.pipeStreams.Load() != 0 || p.inflight != 0 {
		t.Fatalf("final offset %d vs %d slots %d inflight %d", off, hi+1, f.s.pipeStreams.Load(), p.inflight)
	}
	return peak
}

func TestMA125Pipeline(t *testing.T) {
	for _, m := range []string{"deflate", "raw", "loose"} {
		t.Run(m, func(t *testing.T) {
			config125(t, 8<<20)
			f := pipeFixture125(t, m)
			for _, r := range [][2]int64{{0, int64(len(f.body)) - 1}, {63, int64(len(f.body)) - 211}, {19, 76939}} {
				p := f.reader(t, r[0], r[1])
				tr := f.s.packTrace
				startRuns, startReads, startBytes := tr.Runs.Load(), tr.ReadAts.Load(), tr.StoredBytes.Load()
				p.fill()
				backing := p.queue[:cap(p.queue)]
				queued := backing[0]
				first, err := p.next()
				at := r[0] + int64(len(first))
				if err != nil || at > r[1]+1 || !bytes.Equal(first, f.body[r[0]:at]) || p.cur != queued {
					t.Fatal("wrong first chunk or first queued task", err)
				}
				retired := 0
				tailStillLive := len(backing) > 1 && cap(p.queue) > 0 && &p.queue[:cap(p.queue)][0] == &backing[1]
				if backing[0] != nil {
					retired = 1
				}
				peak := take125(t, f, p, at, r[1], true)
				fmt.Printf("PIPE125\t%s\t%d\t%d\t%d\t%t\t%d\t%d\t%d\t%d\n", m, r[0], r[1], peak, tailStillLive, retired, tr.Runs.Load()-startRuns, tr.ReadAts.Load()-startReads, tr.StoredBytes.Load()-startBytes)
				if os.Getenv("MA125_BOUND") == "1" && peak > pipeInflightBytes {
					t.Fatalf("planned %d > %d", peak, pipeInflightBytes)
				}
				if os.Getenv("MA125_CLEAR") == "1" && retired != 0 {
					t.Fatalf("consumed head remains in backing array (tail live = %t)", tailStillLive)
				}
				if _, e := p.next(); e != io.EOF {
					t.Fatal("second EOF", e)
				}
				p.close()
			}
		})
	}
}
func TestMA125BudgetSmallAndCancel(t *testing.T) {
	config125(t, 127)
	f := pipeFixture125(t, "deflate")
	for _, take := range []bool{false, true, true, false} {
		p := f.reader(t, 99, int64(len(f.body))-1)
		if take {
			x, e := p.next()
			if e != nil || !bytes.Equal(x, f.body[99:99+int64(len(x))]) {
				t.Fatal(e)
			}
			fmt.Printf("SHORT125\t%d\t%d\n", p.inflight, p.cur.n)
			if os.Getenv("MA125_BOUND") == "1" && os.Getenv("MA125_SPLIT") == "1" && p.cur.n != 1 {
				t.Fatal("budget must admit at most the unavoidable single chunk")
			}
		}
		p.close()
		p.close()
		if p.inflight != 0 || f.s.pipeStreams.Load() != 0 || p.cur != nil || p.queue != nil {
			t.Fatal("cleanup state leaked")
		}
	}
}
func BenchmarkMA125(b *testing.B) {
	for _, m := range []string{"deflate", "raw", "loose"} {
		b.Run(m, func(b *testing.B) {
			config125(b, 8<<20)
			f := pipeFixture125(b, m)
			b.ReportAllocs()
			b.SetBytes(int64(len(f.body)))
			b.ResetTimer()
			for range b.N {
				p := f.reader(b, 0, int64(len(f.body))-1)
				take125(b, f, p, 0, int64(len(f.body))-1, false)
				p.close()
			}
		})
	}
}

func TestMA125Capacity(t *testing.T) {
	config125(t, 8<<20)
	f := pipeFixture125(t, "fragment")
	p := f.reader(t, 0, int64(len(f.body))-1)
	defer p.close()
	p.fill()
	p.wg.Wait()
	reads, decoded := 0, 0
	for _, r := range p.queue {
		if r.pr == nil || len(r.data) == 0 {
			t.Fatal("missing packed run")
		}
		reads += cap(r.pr.buf)
		decoded += cap(r.pr.arena)
	}
	fmt.Printf("ARENA125\t%d\t%d\t%d\t%d\n", len(p.queue), p.inflight, reads, decoded)
	if os.Getenv("MA125_POOLS") == "1" && decoded > int(p.inflight)+len(p.queue)*(512<<10) {
		t.Fatal("padded decode arena exceeded its size classes")
	}
	take125(t, f, p, 0, int64(len(f.body))-1, true)
}
