package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogNativeVLBlocks2591(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Path string
		Sparse     bool
		Offsets    []uint64
		Files      map[string]struct {
			SHA   string
			Bytes int64
		}
		Queries []struct {
			Chunk, Block, Plain, Encoded int
			SHA, HeaderSHA               string
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2590/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	total := 0
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			root, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(root.Tree, root.Gen)
			must(e)
			var totalSource int64
			for k, f := range r.Files {
				var src, dst string
				if r.Sparse {
					src = filepath.Join(r.Path, k)
					dst = "/frame/" + k
				} else {
					src = r.Path
					dst = "/frame"
				}
				b, e := os.ReadFile(src)
				must(e)
				if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
					t.Fatal("actual frame pin", src)
				}
				totalSource += f.Bytes
				must(w.MkdirAll(filepath.Dir(dst), 0700))
				x, e := w.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := x.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("source write")
				}
				must(x.Close())
			}
			root, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
			must(e)
			defer rd.Close()
			stats := &b2IOStats{}
			open := func(path string) (*b2Source, error) {
				f, e := rd.Open(path)
				if e != nil {
					return nil, e
				}
				return &b2Source{r: f, size: f.Info.Size, stats: stats}, nil
			}
			name := "/frame"
			var lookup func(uint64) (*b2Source, error)
			if r.Sparse {
				name += "/chunks.b2frame"
				lookup = func(id uint64) (*b2Source, error) { return open(fmt.Sprintf("/frame/%08X.chunk", id)) }
			}
			src, e := open(name)
			must(e)
			v, e := openVLFrame2591(src, lookup)
			must(e)
			if !slices.Equal(v.offsets, r.Offsets) {
				t.Fatal("actual offsets")
			}
			metadata := stats.bytes
			var selected int64
			cache := map[int]*vlChunk2591{}
			for _, q := range r.Queries {
				c := cache[q.Chunk]
				if c == nil {
					c, e = v.chunk(q.Chunk)
					must(e)
					cache[q.Chunk] = c
				}
				if fmt.Sprintf("%x", sha256.Sum256(c.h)) != q.HeaderSHA {
					t.Fatal("chunk header proof")
				}
				out, e := c.block(q.Block)
				must(e)
				if len(out) != q.Plain || fmt.Sprintf("%x", sha256.Sum256(out)) != q.SHA {
					t.Fatal("actual independently decoded VL block", r.Name, q)
				}
				selected += int64(len(out))
				total++
			}
			// One selected block with fresh directory/source; report logical source bytes,
			// not physical pack I/O.
			pointStats := &b2IOStats{}
			openPoint := func(path string) (*b2Source, error) {
				f, e := rd.Open(path)
				if e != nil {
					return nil, e
				}
				return &b2Source{r: f, size: f.Info.Size, stats: pointStats}, nil
			}
			var pointLookup func(uint64) (*b2Source, error)
			if r.Sparse {
				pointLookup = func(id uint64) (*b2Source, error) { return openPoint(fmt.Sprintf("/frame/%08X.chunk", id)) }
			}
			ps, e := openPoint(name)
			must(e)
			pv, e := openVLFrame2591(ps, pointLookup)
			must(e)
			q := r.Queries[len(r.Queries)/2]
			pc, e := pv.chunk(q.Chunk)
			must(e)
			b, e := pc.block(q.Block)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
				t.Fatal("point exact")
			}
			must(rd.Check())
			vfy, e := s.Verify(true)
			must(e)
			if !vfy.OK() {
				t.Fatal(vfy.Issues)
			}
			t.Logf("actual %s chunks=%d selected blocks=%d decoded=%d logical source=%d metadata=%d fresh point=%d source total=%d", r.Name, len(v.offsets), len(r.Queries), selected, stats.bytes, metadata, pointStats.bytes, totalSource)
		})
	}
	t.Logf("actual VL source stages=%d selected blocks=%d", len(rows), total)
}

type vlFrame2591 struct {
	r                    *b2Source
	lookup               func(uint64) (*b2Source, error)
	header, end, logical int64
	offsets              []uint64
	limits               map[uint64]int64
	sparse               bool
}

func openVLFrame2591(r *b2Source, lookup func(uint64) (*b2Source, error)) (*vlFrame2591, error) {
	h, e := r.at(0, 94)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(h[:11], []byte{0x9e, 0xa8, 'b', '2', 'f', 'r', 'a', 'm', 'e', 0, 0xd2}) || h[15] != 0xcf || binary.BigEndian.Uint64(h[16:]) != uint64(r.size) || h[24] != 0xa4 || h[25] != 0xd3 || h[29] != 0xd3 || h[38] != 0xd3 {
		return nil, fmt.Errorf("VL frame header")
	}
	hl, data := int64(binary.BigEndian.Uint32(h[11:])), binary.BigEndian.Uint64(h[39:])
	sparse := h[26] == 1
	if h[26] != 0 && !sparse || sparse != (lookup != nil) || hl < 94 || hl > r.size || !sparse && data > uint64(r.size-hl) {
		return nil, fmt.Errorf("VL frame extent")
	}
	v := &vlFrame2591{r: r, lookup: lookup, header: hl, end: hl, logical: int64(binary.BigEndian.Uint64(h[30:])), limits: map[uint64]int64{}, sparse: sparse}
	if v.logical < 0 {
		return nil, fmt.Errorf("VL logical extent")
	}
	if !sparse {
		v.end += int64(data)
	}
	tr, e := r.at(r.size-23, 23)
	if e != nil {
		return nil, e
	}
	if tr[0] != 0xce || tr[5] != 0xd8 {
		return nil, fmt.Errorf("VL trailer")
	}
	t := int64(binary.BigEndian.Uint32(tr[1:]))
	if t < 23 || t > r.size-v.end {
		return nil, fmt.Errorf("VL trailer extent")
	}
	if v.end == r.size-t {
		if data != 0 || v.logical != 0 {
			return nil, fmt.Errorf("VL empty frame extent")
		}
		return v, nil
	}
	idx, e := b2OpenChunk(r, v.end, r.size-t)
	if e != nil {
		return nil, e
	}
	if idx.n%8 != 0 || v.end+int64(idx.cb) != r.size-t {
		return nil, fmt.Errorf("VL directory extent")
	}
	raw := make([]byte, 0, idx.n)
	for k := 0; k < idx.nb; k++ {
		b, e := idx.block(k)
		if e != nil {
			return nil, e
		}
		raw = append(raw, b...)
	}
	var physical []uint64
	for i := 0; i < len(raw); i += 8 {
		off := binary.LittleEndian.Uint64(raw[i:])
		if !sparse && off >= data || sparse && off > 0xffffffff {
			return nil, fmt.Errorf("VL physical offset")
		}
		v.offsets = append(v.offsets, off)
		if _, ok := v.limits[off]; !ok {
			physical = append(physical, off)
			v.limits[off] = 0
		}
	}
	slices.Sort(physical)
	for i, off := range physical {
		if sparse {
			continue
		}
		end := v.end
		if i+1 < len(physical) {
			end = hl + int64(physical[i+1])
		}
		v.limits[off] = end
	}
	return v, nil
}

type vlChunk2591 struct {
	r            *b2Source
	off          int64
	h            []byte
	n, cb        int
	starts, ends []int
}

func (v *vlFrame2591) chunk(j int) (*vlChunk2591, error) {
	if j < 0 || j >= len(v.offsets) {
		return nil, fmt.Errorf("VL chunk ordinal")
	}
	id := v.offsets[j]
	r, at, limit := v.r, v.header+int64(id), v.limits[id]
	if v.sparse {
		var e error
		r, e = v.lookup(id)
		if e != nil {
			return nil, e
		}
		at, limit = 0, r.size
	}
	h, e := r.at(at, 32)
	if e != nil {
		return nil, e
	}
	n, nb, cb := int(binary.LittleEndian.Uint32(h[4:])), int(binary.LittleEndian.Uint32(h[8:])), int(binary.LittleEndian.Uint32(h[12:]))
	if h[0] != 6 || h[1] != 1 || h[2]&5 != 5 || h[2]&0x10 == 0 || h[2]&0x0a != 0 || h[3] != 1 || h[30] != 1 || h[31] != 0 || h[23] != 0 || !volIsZero(h[16:22]) || !volIsZero(h[24:30]) || n < 1 || n > arrayMaxChunk || nb < 1 || nb > n || cb < 32 || nb > (cb-32)/8 || int64(cb) > limit-at || v.sparse && int64(cb) != r.size {
		return nil, fmt.Errorf("VL known chunk geometry")
	}
	table, e := r.at(at+32, 4*nb)
	if e != nil {
		return nil, e
	}
	c := &vlChunk2591{r: r, off: at, h: h, n: n, cb: cb, starts: make([]int, nb), ends: make([]int, nb)}
	order := make([]int, nb)
	for i := range order {
		c.starts[i] = int(binary.LittleEndian.Uint32(table[i*4:]))
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return c.starts[a] - c.starts[b] })
	if c.starts[order[0]] != 32+4*nb {
		return nil, fmt.Errorf("VL first block extent")
	}
	for i, k := range order {
		a, z := c.starts[k], cb
		if i+1 < nb {
			z = c.starts[order[i+1]]
		}
		if a < 32+4*nb || z <= a+4 || z > cb {
			return nil, fmt.Errorf("VL block bounds")
		}
		c.ends[k] = z
	}
	return c, nil
}
func (c *vlChunk2591) block(k int) ([]byte, error) {
	if k < 0 || k >= len(c.starts) {
		return nil, fmt.Errorf("VL selected block ordinal")
	}
	p, e := c.r.at(c.off+int64(c.starts[k]), c.ends[k]-c.starts[k])
	if e != nil {
		return nil, e
	}
	want := int(binary.LittleEndian.Uint32(p))
	p = p[4:]
	if want < 1 || want > c.n || len(p) > want {
		return nil, fmt.Errorf("VL decoded block extent")
	}
	if len(p) == want {
		return p, nil
	}
	var b []byte
	switch c.h[2] >> 5 {
	case 0:
		b = make([]byte, want)
		e = arrayDecodeBloscLZ(b, p)
	case 1:
		b, _, e = hcLz4z3Decode(p, want, hcLz4z3Limits{MaxDecoded: want})
	case 3:
		r := bytes.NewReader(p)
		var z io.ReadCloser
		z, e = zlib.NewReader(r)
		if e == nil {
			b, e = io.ReadAll(io.LimitReader(z, int64(want)+1))
			e = errors.Join(e, z.Close())
			if e == nil && r.Len() != 0 {
				e = fmt.Errorf("VL zlib tail")
			}
		}
	case 4:
		b, e = arrayUnzstd(p, int64(want))
	default:
		return nil, fmt.Errorf("VL codec outside qualified set")
	}
	if e != nil || len(b) != want {
		return nil, fmt.Errorf("VL exact block bytes %d/%d: %v", len(b), want, e)
	}
	return b, nil
}
