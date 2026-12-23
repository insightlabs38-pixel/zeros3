package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

// Rooted raw pack parts. Fixed rows are regenerated exactly; the original
// rooted layout parser has already checked all offsets, sizes and index root.
type prot222Part struct {
	lo, hi int64
	kind   byte
	row    int
}
type prot222Cross struct {
	data []byte
	n    int
}
type prot222Cursor struct {
	i   int
	pos int64
	h   hash.Hash
}
type prot222Verifier struct {
	parts        []prot222Part
	entries      []packEntry
	cursors      []prot222Cursor
	cross        map[int]*prot222Cross
	crossedBytes int64
	footer       []byte
	end          int64
}

func prot222New(f io.ReaderAt, g protGeom, entries []packEntry) (*prot222Verifier, error) {
	v := &prot222Verifier{entries: entries, cursors: make([]prot222Cursor, g.k), cross: map[int]*prot222Cross{}, end: g.size - packFooterSize, footer: make([]byte, packFooterSize)}
	if _, e := f.ReadAt(v.footer, v.end); e != nil {
		return nil, e
	}
	pos := int64(0)
	add := func(n int64, kind byte, row int) {
		v.parts = append(v.parts, prot222Part{pos, pos + n, kind, row})
		pos += n
	}
	add(packHeaderSize, 'h', 0)
	for i, e := range entries {
		add(packRecordHeaderSizeV2, 'r', i)
		if pos != int64(e.off) {
			return nil, fmt.Errorf("layout offset")
		}
		add(int64(e.stored), 'p', i)
	}
	for i := range entries {
		add(packIndexEntrySize, 'i', i)
	}
	if pos != v.end {
		return nil, fmt.Errorf("layout length")
	}
	for i, p := range v.parts {
		if p.kind == 'p' && p.lo/g.colLen() != (p.hi-1)/g.colLen() {
			// At most one record crosses each column boundary; retain only those
			// pieces, each bounded by the already validated native raw record size.
			v.cross[i] = &prot222Cross{data: make([]byte, p.hi-p.lo)}
			v.crossedBytes += p.hi - p.lo
		}
	}
	if len(v.cross) > g.k-1 || v.crossedBytes > int64(g.k-1)*maxPackedChunkBytes {
		return nil, fmt.Errorf("crossing workspace bound")
	}
	for j := range g.k {
		pos := int64(j) * g.colLen()
		v.cursors[j] = prot222Cursor{i: sort.Search(len(v.parts), func(i int) bool { return v.parts[i].hi > pos }), pos: pos, h: sha256.New()}
	}
	return v, nil
}
func (v *prot222Verifier) add(j int, pos int64, b []byte) error {
	c := &v.cursors[j]
	if c.pos != pos {
		return fmt.Errorf("noncontiguous column")
	}
	var fixed [packIndexEntrySize]byte
	for len(b) > 0 {
		if c.pos >= v.end {
			off := c.pos - v.end
			if off < 0 || off+int64(len(b)) > int64(len(v.footer)) || !bytes.Equal(b, v.footer[off:off+int64(len(b))]) {
				return fmt.Errorf("footer identity")
			}
			c.pos += int64(len(b))
			return nil
		}
		if c.i >= len(v.parts) {
			return fmt.Errorf("part missing")
		}
		p := v.parts[c.i]
		if c.pos < p.lo || c.pos >= p.hi {
			return fmt.Errorf("part offset")
		}
		n := min(int64(len(b)), p.hi-c.pos)
		data := b[:n]
		off := c.pos - p.lo
		if p.kind == 'p' {
			if x := v.cross[c.i]; x != nil {
				copy(x.data[off:off+n], data)
				x.n += int(n)
			} else {
				if off == 0 {
					c.h.Reset()
				}
				c.h.Write(data)
				if c.pos+n == p.hi && [32]byte(c.h.Sum(nil)) != v.entries[p.row].sha {
					return fmt.Errorf("payload digest")
				}
			}
		} else {
			switch p.kind {
			case 'h':
				putPackHeaderV(fixed[:], true)
			case 'r':
				putPackRecordHeader(fixed[:], v.entries[p.row])
			case 'i':
				putPackIndexEntry(fixed[:], v.entries[p.row])
			default:
				return fmt.Errorf("unknown fixed part")
			}
			if !bytes.Equal(data, fixed[off:off+n]) {
				return fmt.Errorf("fixed bytes")
			}
		}
		c.pos += n
		b = b[n:]
		if c.pos == p.hi {
			c.i++
		}
	}
	return nil
}
func (v *prot222Verifier) finish(g protGeom) error {
	for j, c := range v.cursors {
		if c.pos != int64(j)*g.colLen()+g.colBytes(j) {
			return fmt.Errorf("column coverage")
		}
	}
	for i, x := range v.cross {
		if x.n != len(x.data) || sha256.Sum256(x.data) != v.entries[v.parts[i].row].sha {
			return fmt.Errorf("crossing payload digest")
		}
	}
	return nil
}

// Reference, not a change to native protection policy. For native rooted,
// all-raw packs only, proof each column in ascending byte order while coding
// stripe windows. Every exact fixed and payload byte is covered; nonrooted
// uses the existing whole-sequential-proof algorithm.
func prot222Encode(f io.ReaderAt, id string, g protGeom, st *protEncodeStats, data func(j int, off int64, b []byte) error, parity func(i int, off int64, b []byte) error) ([][][32]byte, int64, error) {
	entries, sum, e := readPackLayout(f, g.size)
	if e != nil {
		return nil, 0, e
	}
	root, ok := packRootOf(entries)
	if !ok || root != sum {
		out, e := protEncode(f, id, g, st, data, parity)
		return out, 0, e
	}
	if hex.EncodeToString(sum[:]) != id {
		return nil, 0, fmt.Errorf("pack identity")
	}
	v, e := prot222New(f, g, entries)
	if e != nil {
		return nil, 0, e
	}
	sums := make([][][32]byte, g.k+g.m)
	longest := g.colBytes(0)
	window := longest
	if g.m > 0 {
		window = min(longest, max(g.slice, protWindow/int64(g.m)/g.slice*g.slice))
	}
	acc := make([][]byte, g.m)
	for i := range acc {
		acc[i] = make([]byte, window)
	}
	run := max(g.slice, 256<<10/g.slice*g.slice)
	buf := make([]byte, min(run, longest))
	for lo := int64(0); lo < longest; lo += window {
		hi := min(lo+window, longest)
		for i := range acc {
			acc[i] = acc[i][:hi-lo]
			clear(acc[i])
		}
		for j := range g.k {
			to := min(hi, g.colBytes(j))
			for off := lo; off < to; off += run {
				b := buf[:min(run, to-off)]
				pos := int64(j)*g.colLen() + off
				if _, e = f.ReadAt(b, pos); e != nil {
					return nil, 0, e
				}
				st.ReadBytes += int64(len(b))
				if e = v.add(j, pos, b); e != nil {
					return nil, 0, e
				}
				for u := int64(0); u < int64(len(b)); u += g.slice {
					sums[j] = append(sums[j], sha256.Sum256(b[u:min(u+g.slice, int64(len(b)))]))
				}
				if e = data(j, off, b); e != nil {
					return nil, 0, e
				}
				for i := range acc {
					protFold(acc[i], i, off-lo, b)
				}
			}
			for i := range acc {
				if end := max(0, to-lo); end < hi-lo {
					for range i {
						protDouble(acc[i][end:])
					}
				}
			}
		}
		for i := range acc {
			for u := int64(0); u < hi-lo; u += g.slice {
				sums[g.k+i] = append(sums[g.k+i], sha256.Sum256(acc[i][u:min(u+g.slice, hi-lo)]))
			}
			if e = parity(i, lo, acc[i]); e != nil {
				return nil, 0, e
			}
		}
	}
	if e = v.finish(g); e != nil {
		return nil, 0, e
	}
	return sums, v.crossedBytes, nil
}

type prot222Counting struct {
	io.ReaderAt
	n int64
}

func (c *prot222Counting) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.ReaderAt.ReadAt(b, off)
	c.n += int64(n)
	return n, e
}

func TestBacklogProt222RootedStripe(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_222_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"rooted-mixed", "rooted-random", "nonrooted-mixed"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var comp *packCompressor
			if mode == "nonrooted-mixed" {
				comp = newPackCompressor()
			}
			b, e := s.newPackBuilderAs(tierHot, comp, 1200, true)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Abort()
			rng := rand.New(rand.NewPCG(222, 1))
			added := 0
			n := 0
			for added < 80<<20 {
				size := (23 + rng.IntN(89)) << 10
				data := make([]byte, size)
				if mode != "rooted-random" && added < len(raw)+len(gz)-size {
					src, off := raw, added
					if off+size > len(raw) {
						src, off = gz, added-len(raw)
						if off < 0 {
							off = 0
						}
					}
					if off+size <= len(src) {
						copy(data, src[off:off+size])
					} else {
						for i := range data {
							data[i] = byte(rng.Uint32())
						}
					}
				} else {
					for i := range data {
						data[i] = byte(rng.Uint32())
					}
				}
				sum := sha256.Sum256(data)
				b.Add(sum, data)
				added += len(data)
				n++
			}
			path, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, checked, e := verifyPackFile(path)
			if e != nil || len(entries) != len(checked) {
				t.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			fi, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			if _, ok := packRootOf(entries); ok != (mode != "nonrooted-mixed") {
				t.Fatal("rooted mode mismatch", mode)
			}
			t.Logf("family=%s logical=%d count=%d pack=%d id=%s", mode, added, n, fi.Size(), info.id)
			for _, g := range []protGeom{{k: 4, m: 2, slice: 64 << 10, size: fi.Size()}, {k: 8, m: 2, slice: 64 << 10, size: fi.Size()}, {k: 4, m: 3, slice: 256 << 10, size: fi.Size()}} {
				if !g.valid() {
					t.Fatal(g)
				}
				var baseline [][32]byte
				var baseSums [][][32]byte
				for rep := 0; rep < 4; rep++ {
					for _, variant := range []bool{rep%2 == 1, rep%2 == 0} {
						hs := make([]hash.Hash, g.k+g.m)
						sizes := make([]int64, len(hs))
						for j := range hs {
							hs[j] = sha256.New()
						}
						put := func(j int, off int64, p []byte) error {
							if off != sizes[j] {
								return fmt.Errorf("column ordering")
							}
							hs[j].Write(p)
							sizes[j] += int64(len(p))
							return nil
						}
						ctr := &prot222Counting{ReaderAt: f}
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						at := time.Now()
						var st protEncodeStats
						var sums [][][32]byte
						var cross int64
						if variant {
							sums, cross, e = prot222Encode(ctr, info.id, g, &st, put, func(i int, off int64, p []byte) error { return put(g.k+i, off, p) })
						} else {
							sums, e = protEncode(ctr, info.id, g, &st, put, func(i int, off int64, p []byte) error { return put(g.k+i, off, p) })
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&after)
						if e != nil {
							t.Fatal(e)
						}
						digests := make([][32]byte, len(hs))
						for j, h := range hs {
							if sizes[j] != g.colBytes(j) {
								t.Fatal("coverage", j)
							}
							digests[j] = [32]byte(h.Sum(nil))
						}
						if baseline == nil {
							baseline = digests
							baseSums = sums
						} else if !reflect.DeepEqual(baseline, digests) || !reflect.DeepEqual(baseSums, sums) {
							t.Fatal("column bytes or slice digests disagree")
						}
						t.Logf("mode=%s k=%d m=%d slice=%d rep=%d stripe=%t wall=%s all_read=%d payload_read=%d allocations=%d crossing_bytes=%d", mode, g.k, g.m, g.slice, rep, variant, wall, ctr.n, st.ReadBytes, after.TotalAlloc-before.TotalAlloc, cross)
					}
				}
			}
		})
	}
}
