package main

import (
	"bytes"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type backlog181Span struct {
	start, n, srcOff int
	sum              [32]byte
}

func backlog181Replace(spans []backlog181Span, off int, block []byte, payload map[[32]byte][]byte) []backlog181Span {
	end := off + len(block)
	id := sha256.Sum256(block)
	payload[id] = bytes.Clone(block)
	next := make([]backlog181Span, 0, len(spans)+2)
	put := func(s backlog181Span) {
		if n := len(next); n > 0 {
			prev := &next[n-1]
			if prev.start+prev.n == s.start && prev.sum == s.sum && prev.srcOff+prev.n == s.srcOff {
				prev.n += s.n
				return
			}
		}
		next = append(next, s)
	}
	inserted := false
	for _, s := range spans {
		if s.start+s.n <= off {
			put(s)
			continue
		}
		if s.start >= end {
			if !inserted {
				put(backlog181Span{off, len(block), 0, id})
				inserted = true
			}
			put(s)
			continue
		}
		if s.start < off {
			left := s
			left.n = off - s.start
			put(left)
		}
		if !inserted {
			put(backlog181Span{off, len(block), 0, id})
			inserted = true
		}
		if s.start+s.n > end {
			right := s
			right.start = end
			right.srcOff += end - s.start
			right.n = s.start + s.n - end
			put(right)
		}
	}
	if !inserted {
		put(backlog181Span{off, len(block), 0, id})
	}
	return next
}
func backlog181Price(t *testing.T, spans []backlog181Span, payload map[[32]byte][]byte, want []byte, initial map[[32]byte]bool) (rows, live, unused, additional int64) {
	t.Helper()
	type region struct{ lo, hi int }
	use := map[[32]byte][]region{}
	at := 0
	for _, s := range spans {
		b := payload[s.sum]
		if s.start != at || s.srcOff < 0 || s.srcOff+s.n > len(b) || sha256.Sum256(b) != s.sum || !bytes.Equal(b[s.srcOff:s.srcOff+s.n], want[s.start:s.start+s.n]) {
			t.Fatal("range model mismatch", at)
		}
		at += s.n
		use[s.sum] = append(use[s.sum], region{s.srcOff, s.srcOff + s.n})
	}
	if at != len(want) {
		t.Fatal("range model length")
	}
	for id, rs := range use {
		size := len(payload[id])
		live += int64(size)
		if !initial[id] {
			additional += int64(size)
		}
		slices.SortFunc(rs, func(a, b region) int { return a.lo - b.lo })
		var used, hi int
		for _, r := range rs {
			if r.hi > hi {
				used += r.hi - max(hi, r.lo)
				hi = r.hi
			}
		}
		unused += int64(size - used)
	}
	return int64(len(spans)), live, unused, additional
}
func backlog181Native(t *testing.T, s *Store, v *VolumeRoot) (nodes, nodeBytes, blocks, blockBytes int64, ids map[[32]byte]bool) {
	t.Helper()
	ids = map[[32]byte]bool{}
	s.volWalk([]volRootRefs{{key: v.key(), refs: v.refs(), geo: v.geo}}, func(n *volWalkNode, p volParsed, e error) {
		if e != nil {
			t.Fatal(e)
		}
		nodes++
		nodeBytes += int64(n.ref.n)
		for _, sum := range p.blocks {
			if !ids[sum] {
				ids[sum] = true
				blocks++
				blockBytes += p.bs
			}
		}
	})
	return
}
func TestBacklogVolume181Extents(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, family := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, family))
		if e != nil {
			t.Fatal(e)
		}
		for _, pattern := range []string{"sequential", "random"} {
			t.Run(filepath.Base(family)+"/"+pattern, func(t *testing.T) {
				const size = 16 << 20
				const bs = 4096
				initial := raw[:size]
				want := bytes.Clone(initial)
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				done := s.beginOp()
				_, e = s.appendObject(appendRequest{bucket: "b", key: "file", off: 0, size: size, id: "initial"}, bytes.NewReader(initial))
				done()
				if e != nil {
					t.Fatal(e)
				}
				_, m, e := s.headServed("b", "file")
				if e != nil {
					t.Fatal(e)
				}
				var spans []backlog181Span
				payload := map[[32]byte][]byte{}
				baseIDs := map[[32]byte]bool{}
				at := 0
				for i := 0; i < m.chunkCount(); i++ {
					sum := m.sum(i)
					n := int(m.length(i))
					q := initial[at : at+n]
					if sha256.Sum256(q) != sum {
						t.Fatal("native CDC mismatch")
					}
					payload[sum] = q
					baseIDs[sum] = true
					spans = append(spans, backlog181Span{at, n, 0, sum})
					at += n
				}
				v, e := s.VolumeCreate(size, VolumeGeometry{})
				if e != nil {
					t.Fatal(e)
				}
				w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				if n, e := w.WriteAt(initial, 0); e != nil || n != size {
					t.Fatal(n, e)
				}
				v, e = w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				nodes, nodeBytes, blocks, blockBytes, ids := backlog181Native(t, s, v)
				var share int
				for id := range ids {
					if baseIDs[id] {
						share++
					}
				}
				rows, live, unused, extra := backlog181Price(t, spans, payload, want, baseIDs)
				t.Logf("family=%s pattern=%s stage=initial nativeCDC=%d nativeMapNodes=%d nativeMapBytes=%d nativeBlocks=%d nativeBlockBytes=%d sharedIDs=%d modelRows=%d modelMapBytes=%d modelLive=%d modelUnused=%d modelAdditional=%d", filepath.Base(family), pattern, m.chunkCount(), nodes, nodeBytes, blocks, blockBytes, share, rows, rows*56, live, unused, extra)
				rng := rand.New(rand.NewPCG(187, 1))
				for step := 0; step < 3; step++ {
					count := []int{16, 128, 512}[step]
					for i := 0; i < count; i++ {
						pos := step*1024 + i
						if pattern == "random" {
							pos = rng.IntN(size / bs)
						}
						off := pos * bs
						source := size + (step*512+i)*bs%(len(raw)-size-bs)
						q := raw[source : source+bs]
						if n, e := w.WriteAt(q, int64(off)); e != nil || n != bs {
							t.Fatal(n, e)
						}
						copy(want[off:off+bs], q)
						spans = backlog181Replace(spans, off, q, payload)
					}
					v, e = w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					nodes, nodeBytes, blocks, blockBytes, ids = backlog181Native(t, s, v)
					rows, live, unused, extra = backlog181Price(t, spans, payload, want, baseIDs)
					t.Logf("family=%s pattern=%s stage=%d nativeMapNodes=%d nativeMapBytes=%d nativeBlocks=%d nativeBlockBytes=%d modelRows=%d modelMapBytes=%d modelLive=%d modelUnused=%d modelAdditional=%d", filepath.Base(family), pattern, count, nodes, nodeBytes, blocks, blockBytes, rows, rows*56, live, unused, extra)
					rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
					if e != nil {
						t.Fatal(e)
					}
					got := make([]byte, size)
					n, e := rd.ReadAt(got, 0)
					rd.Close()
					if e != nil || n != size || !bytes.Equal(got, want) {
						t.Fatal("native volume mismatch", n, e)
					}
				}
				w.Close()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(s.root)
				if e != nil {
					t.Fatal(e)
				}
				rd, e := s.VolumeOpenReader(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				got := make([]byte, size)
				n, e := rd.ReadAt(got, 0)
				rd.Close()
				if e != nil || n != size || !bytes.Equal(got, want) {
					t.Fatal("reopen", n, e)
				}
				r, e := s.Verify(true)
				if e != nil || !r.OK() {
					t.Fatal(e, r.Issues)
				}
			})
		}
	}
}
