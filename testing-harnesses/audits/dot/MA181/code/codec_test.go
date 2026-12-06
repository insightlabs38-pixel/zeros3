package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type ma181Spot struct {
	segment   int
	offset    uint64
	wire, raw uint32
}
type ma181Capsule struct {
	dir   string
	pages map[[32]byte]ma181Spot
	segs  []ma180Segment
}

func ma181Write(t *testing.T, s *Store, p ma180Placement, dst string) ma181Capsule {
	t.Helper()
	out := ma181Capsule{dir: dst, pages: map[[32]byte]ma181Spot{}, segs: p.segs}
	type pageRef struct {
		k [32]byte
		q ma180PageSpot
	}
	groups := map[int][]pageRef{}
	for k, q := range p.pages {
		groups[q.segment] = append(groups[q.segment], pageRef{k, q})
	}
	idx := append([]byte("M181IDX1"), make([]byte, 8)...)
	binary.BigEndian.PutUint32(idx[8:12], uint32(len(p.segs)))
	binary.BigEndian.PutUint32(idx[12:16], uint32(len(p.pages)))
	var z bytes.Buffer
	fl, e := flate.NewWriter(&z, flate.DefaultCompression)
	if e != nil {
		t.Fatal(e)
	}
	for _, seg := range p.segs {
		pp := groups[seg.ID]
		sort.Slice(pp, func(i, j int) bool { return pp[i].q.offset < pp[j].q.offset })
		sp := ma180Paths(p.root, seg.ID)
		data, e := readBoundedFile(sp.path, 256<<10)
		if e != nil {
			t.Fatal(e)
		}
		var body []byte
		for _, ref := range pp {
			q := ref.q
			raw := data[q.offset : q.offset+uint64(q.n)]
			if sha256.Sum256(raw) != ref.k {
				t.Fatal("old page cannot be verified")
			}
			z.Reset()
			fl.Reset(&z)
			if _, e = fl.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = fl.Close(); e != nil {
				t.Fatal(e)
			}
			wire := raw
			if (z.Len()+8)*100 <= 95*len(raw) {
				wire = z.Bytes()
			}
			out.pages[ref.k] = ma181Spot{seg.ID, uint64(len(body)), uint32(len(wire)), uint32(len(raw))}
			body = append(body, wire...)
		}
		if e = writeFileDurable(filepath.Join(s.root, "tmp"), ma180Paths(dst, seg.ID).path, body); e != nil {
			t.Fatal(e)
		}
		idx = binary.BigEndian.AppendUint32(idx, uint32(seg.ID))
		idx = binary.BigEndian.AppendUint64(idx, uint64(len(body)))
	}
	ordered := make([][32]byte, 0, len(out.pages))
	for k := range out.pages {
		ordered = append(ordered, k)
	}
	sort.Slice(ordered, func(i, j int) bool { return bytes.Compare(ordered[i][:], ordered[j][:]) < 0 })
	for _, k := range ordered {
		q := out.pages[k]
		idx = append(idx, k[:]...)
		idx = binary.BigEndian.AppendUint32(idx, uint32(q.segment))
		idx = binary.BigEndian.AppendUint64(idx, q.offset)
		idx = binary.BigEndian.AppendUint32(idx, q.wire)
		idx = binary.BigEndian.AppendUint32(idx, q.raw)
	}
	h := sha256.Sum256(idx)
	idx = append(idx, h[:]...)
	if e = syncDir(dst); e != nil {
		t.Fatal(e)
	}
	if e = writeFileDurable(filepath.Join(s.root, "tmp"), filepath.Join(dst, "catalog.idx"), idx); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(dst); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(filepath.Dir(dst)); e != nil {
		t.Fatal(e)
	}
	return out
}
func ma181Open(dir string) (ma181Capsule, error) {
	p := ma181Capsule{dir: dir}
	b, e := readBoundedFile(filepath.Join(dir, "catalog.idx"), 32<<20)
	if e != nil {
		return p, e
	}
	if len(b) < 48 || len(b) > 32<<20 || string(b[:8]) != "M181IDX1" {
		return p, errors.New("invalid codec index frame")
	}
	h := sha256.Sum256(b[:len(b)-32])
	if !bytes.Equal(h[:], b[len(b)-32:]) {
		return p, errors.New("codec index digest differs")
	}
	nseg, nrow := uint64(binary.BigEndian.Uint32(b[8:12])), uint64(binary.BigEndian.Uint32(b[12:16]))
	if 48+nseg*12+nrow*52 != uint64(len(b)) {
		return p, errors.New("codec index geometry differs")
	}
	ends := make(map[int]uint64, nseg)
	groups := make(map[int][]ma181Spot, nseg)
	at := 16
	prior := -1
	for range nseg {
		id, n := int(binary.BigEndian.Uint32(b[at:])), binary.BigEndian.Uint64(b[at+4:])
		if id < 0 || id <= prior || n == 0 || n > 256<<10 {
			return p, errors.New("invalid codec segment shape")
		}
		fi, e := os.Stat(ma180Paths(dir, id).path)
		if e != nil {
			return p, e
		}
		if uint64(fi.Size()) != n {
			return p, errors.New("codec segment length mismatch")
		}
		ends[id] = n
		p.segs = append(p.segs, ma180Segment{ID: id})
		prior = id
		at += 12
	}
	p.pages = make(map[[32]byte]ma181Spot, nrow)
	var prev [32]byte
	for i := range nrow {
		key := [32]byte(b[at : at+32])
		q := ma181Spot{int(binary.BigEndian.Uint32(b[at+32:])), binary.BigEndian.Uint64(b[at+36:]), binary.BigEndian.Uint32(b[at+44:]), binary.BigEndian.Uint32(b[at+48:])}
		end, ok := ends[q.segment]
		if !ok || (i > 0 && bytes.Compare(prev[:], key[:]) >= 0) || q.wire == 0 || q.wire > q.raw || q.raw > metaPageLimit || q.offset > end || uint64(q.wire) > end-q.offset {
			return p, errors.New("invalid codec page geometry")
		}
		p.pages[key] = q
		groups[q.segment] = append(groups[q.segment], q)
		prev = key
		at += 52
	}
	for id, end := range ends {
		spans := groups[id]
		sort.Slice(spans, func(i, j int) bool { return spans[i].offset < spans[j].offset })
		var off uint64
		for _, q := range spans {
			if q.offset != off {
				return p, errors.New("codec page overlap or hole")
			}
			off += uint64(q.wire)
		}
		if off != end {
			return p, errors.New("codec index does not cover payload")
		}
	}
	return p, nil
}

type ma181Memo struct {
	encoded [32]byte
	raw     []byte
}
type ma181Reader struct {
	p                           ma181Capsule
	storage                     ma180Reader
	source                      bytes.Reader
	inflator                    io.ReadCloser
	scratch                     []byte
	cache                       map[[32]byte]ma181Memo
	seen                        map[[32]byte]struct{}
	cached, decodes, hits, mode int
}

func (r *ma181Reader) close() {
	r.storage.close()
	if r.inflator != nil {
		r.inflator.Close()
	}
}
func (r *ma181Reader) read(k [32]byte, owned bool) ([]byte, error) {
	q, ok := r.p.pages[k]
	if !ok {
		return nil, os.ErrNotExist
	}
	wire, e := r.storage.fetch(k, q.wire < q.raw || owned)
	if e != nil {
		return nil, e
	}
	if q.wire == q.raw {
		return wire, nil
	}
	stay := r.mode >= 2
	known := stay
	if r.mode == 3 {
		_, known = r.seen[k]
		if !known && len(r.seen) < 128 {
			if r.seen == nil {
				r.seen = map[[32]byte]struct{}{}
			}
			r.seen[k] = struct{}{}
		}
	}
	var encoded [32]byte
	if known {
		encoded = sha256.Sum256(wire)
		if m, ok := r.cache[k]; ok && m.encoded == encoded {
			r.hits++
			return m.raw, nil
		}
	}
	n := int(q.raw)
	var dst []byte
	wantCache := known && r.cached+n <= 1<<20 && len(r.cache) < 128
	if r.mode > 0 && owned && !wantCache {
		if cap(r.scratch) < n {
			r.scratch = make([]byte, n)
		}
		dst = r.scratch[:n]
	} else {
		dst = make([]byte, n)
	}
	if e = r.decode(wire, dst); e != nil {
		return nil, e
	}
	if wantCache {
		// A future hit is valid only if this decoded page had a current native SHA match.
		if sha256.Sum256(dst) != k {
			return nil, errSnapshotCorrupt
		}
		if r.cache == nil {
			r.cache = map[[32]byte]ma181Memo{}
		}
		r.cache[k] = ma181Memo{encoded, dst}
		r.cached += n
	}
	return dst, nil
}
func (r *ma181Reader) decode(wire, dst []byte) error {
	r.source.Reset(wire)
	var f io.ReadCloser
	if r.mode == 0 {
		f = flate.NewReader(&r.source)
		defer f.Close()
	} else {
		if r.inflator == nil {
			r.inflator = flate.NewReader(&r.source)
		} else if e := r.inflator.(flate.Resetter).Reset(&r.source, nil); e != nil {
			return e
		}
		f = r.inflator
	}
	r.decodes++
	if _, e := io.ReadFull(f, dst); e != nil {
		return e
	}
	var tail [1]byte
	n, e := f.Read(tail[:])
	if n != 0 || e != io.EOF || r.source.Len() != 0 {
		return fmt.Errorf("%w: frame length or trailing bytes differ", errSnapshotCorrupt)
	}
	return nil
}
func ma181ReaderNew(p ma181Capsule, mode int) *ma181Reader {
	spans := ma180Placement{root: p.dir, pages: map[[32]byte]ma180PageSpot{}}
	for k, q := range p.pages {
		spans.pages[k] = ma180PageSpot{q.segment, lr117Pos{q.offset, q.wire}}
	}
	return &ma181Reader{p: p, storage: ma180Reader{p: spans}, mode: mode}
}
