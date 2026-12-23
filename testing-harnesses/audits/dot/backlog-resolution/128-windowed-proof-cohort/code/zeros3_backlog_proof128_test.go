package main

import (
	"bytes"
	"crypto/sha256"
	"hash"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

const proof128Record = 64 << 10

type proof128Base struct {
	st                      *packState
	ids                     [][32]byte
	entries                 map[[32]byte]packEntry
	size                    int64
	h                       packHandles
	cached                  map[int][]byte
	order                   []int
	cap                     int
	reads, decoded, encoded int64
}

func (b *proof128Base) Size() int64 { return b.size }
func (b *proof128Base) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off >= b.size {
		return 0, io.EOF
	}
	done := 0
	for done < len(p) && off < b.size {
		i := int(off / proof128Record)
		r := b.cached[i]
		if r == nil {
			id := b.ids[i]
			e := b.entries[id]
			got, err := b.st.readPackedH(id, packLoc{pack: 0, tier: tierHot, codec: e.codec, stored: e.stored, logical: e.logical, off: e.off}, &b.h)
			if err != nil {
				return done, err
			}
			r = bytes.Clone(got)
			b.reads++
			b.decoded += int64(len(r))
			b.encoded += int64(e.stored)
			if len(b.order) == b.cap {
				delete(b.cached, b.order[0])
				b.order = b.order[1:]
			}
			b.cached[i] = r
			b.order = append(b.order, i)
		}
		n := copy(p[done:], r[off%proof128Record:])
		if n == 0 {
			return done, io.ErrUnexpectedEOF
		}
		off += int64(n)
		done += n
	}
	if done < len(p) {
		return done, io.EOF
	}
	return done, nil
}
func proof128Source(t *testing.T, s *Store, b []byte) (*packState, [][32]byte, map[[32]byte]packEntry) {
	t.Helper()
	c := newPackCompressor()
	c.static = true
	c.num = true
	p, e := s.newPackBuilder(tierHot, c, (len(b)+proof128Record-1)/proof128Record)
	if e != nil {
		t.Fatal(e)
	}
	var ids [][32]byte
	seen := map[[32]byte]bool{}
	for off := 0; off < len(b); off += proof128Record {
		v := b[off:min(off+proof128Record, len(b))]
		id := sha256.Sum256(v)
		ids = append(ids, id)
		if !seen[id] {
			p.Add(id, v)
			seen[id] = true
		}
	}
	path, _, e := p.Finish()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.Remove(path) })
	info, es, e := verifyPackFile(path)
	if e != nil {
		t.Fatal(e)
	}
	entries := map[[32]byte]packEntry{}
	for _, v := range es {
		entries[v.sha] = v
	}
	t.Logf("physical source size=%d pack=%d records=%d native_id=%s", len(b), info.size, len(es), info.id)
	return &packState{packs: []packInfo{info}}, ids, entries
}
func proof128Frame(t *testing.T, h *jhBlock, v int, base *proof128Base, at, end int64, ex *authExecState, dst []byte) []byte {
	t.Helper()
	p, e := h.frame(v, at, end, 0)
	if e != nil {
		t.Fatal(e)
	}
	dst = dst[:end-at]
	n, e := ex.run(p, []authBody{base}, dst, at)
	if e != nil || n != len(dst) {
		t.Fatalf("verified read %d %v", n, e)
	}
	return dst
}
func proof128Case(t *testing.T, src, extra []byte) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	st, ids, entries := proof128Source(t, s, src)
	edits := hist125Edits(src, extra)
	prm := dwDcoreLocalParams([]int{rgDefaultLocality})
	root := sha256.Sum256(src)
	var ms []jhEdit
	prev := src
	for v := range hist125Versions {
		next := bytes.Clone(prev)
		hist125Apply(next, 0, edits[v:v+1])
		x, e := dwDcoreBuildIndex([][]byte{prev}, prm)
		if e != nil {
			t.Fatal(e)
		}
		ms = append(ms, jhEdit{sha256.Sum256(next), int64(len(next)), v, x.MatchLocal(next, rgDefaultLocality)})
		prev = next
	}
	blob := jhEncode([]xdBaseRef{{root, int64(len(src))}}, ms, false)
	if len(blob) == 0 {
		t.Fatal("joint encode")
	}
	for _, capacity := range []int{1, 4, 16} {
		for _, shared := range []bool{false, true} {
			h, e := jhOpen(blob)
			if e != nil {
				t.Fatal(e)
			}
			for i := range ms {
				if _, e = h.path(i); e != nil {
					t.Fatal(e)
				}
			}
			fresh := func() *proof128Base {
				return &proof128Base{st: st, ids: ids, entries: entries, size: int64(len(src)), h: packHandles{scratch: true}, cached: map[int][]byte{}, cap: capacity}
			}
			hashes := make([]hash.Hash, len(ms))
			for i := range hashes {
				hashes[i] = sha256.New()
			}
			var rd, dec, enc int64
			closeBase := func(b *proof128Base) { rd += b.reads; dec += b.decoded; enc += b.encoded; b.h.close() }
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at, cpu := time.Now(), heat93CPU()
			dst := make([]byte, jhFrameSpan)
			if shared {
				b := fresh()
				var ex authExecState
				for off := int64(0); off < int64(len(src)); off += jhFrameSpan {
					end := min(off+jhFrameSpan, int64(len(src)))
					for v := range ms {
						hashes[v].Write(proof128Frame(t, h, v, b, off, end, &ex, dst))
					}
				}
				closeBase(b)
			} else {
				for v := range ms {
					b := fresh()
					var ex authExecState
					for off := int64(0); off < int64(len(src)); off += jhFrameSpan {
						hashes[v].Write(proof128Frame(t, h, v, b, off, min(off+jhFrameSpan, int64(len(src))), &ex, dst))
					}
					closeBase(b)
				}
			}
			runtime.ReadMemStats(&z)
			for i, hh := range hashes {
				if !bytes.Equal(hh.Sum(nil), ms[i].sha[:]) {
					t.Fatal("full independent member digest")
				}
			}
			t.Logf("shared=%v memo_records=%d bounded_memo=%d source_reads=%d decoded=%d encoded=%d all_output=%d alloc=%d cpu=%s wall=%s blockSHA=%x", shared, capacity, capacity*proof128Record, rd, dec, enc, len(src)*len(ms), z.TotalAlloc-a.TotalAlloc, heat93CPU()-cpu, time.Since(at), sha256.Sum256(blob))
		}
	}
}
func TestBacklogProof128(t *testing.T) {
	src, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_BASE"))
	if e != nil {
		t.Fatal(e)
	}
	extra, e := os.ReadFile(os.Getenv("ZEROS3_HISTORY125_EDITS"))
	if e != nil {
		t.Fatal(e)
	}
	if len(src) < 8<<20 || len(extra) < 1<<20 {
		t.Fatal("fixture")
	}
	for i := 0; i < 2; i++ {
		t.Run([]string{"first-real-window", "second-real-window"}[i], func(t *testing.T) { proof128Case(t, src[i*(4<<20):(i+1)*(4<<20)], extra) })
	}
}
