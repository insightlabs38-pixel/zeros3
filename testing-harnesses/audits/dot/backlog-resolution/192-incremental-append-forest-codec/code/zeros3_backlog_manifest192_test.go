package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const backlog192LinkBytes = 49

type backlog192Link struct {
	id         [32]byte
	rows, size uint64
	level      uint8
}
type backlog192Root struct {
	width                  int
	sealed, tail           []backlog192Link
	sealedRows, rows, size uint64
	meta                   []byte
}
type backlog192Store struct {
	nodes                                        map[[32]byte][]byte
	writes, hashedRows, branchCreates, readNodes int64
}

func backlog192EncodeLink(b []byte, l backlog192Link) []byte {
	b = append(b, l.id[:]...)
	b = binary.LittleEndian.AppendUint64(b, l.rows)
	b = binary.LittleEndian.AppendUint64(b, l.size)
	return append(b, l.level)
}
func backlog192DecodeLink(b []byte) (backlog192Link, []byte, error) {
	if len(b) < backlog192LinkBytes {
		return backlog192Link{}, nil, fmt.Errorf("short link")
	}
	l := backlog192Link{[32]byte(b[:32]), binary.LittleEndian.Uint64(b[32:40]), binary.LittleEndian.Uint64(b[40:48]), b[48]}
	if l.rows == 0 || l.rows > uint64(maxManifestBin/36) || l.size > math.MaxInt64 || l.level > 32 {
		return l, nil, fmt.Errorf("link bounds")
	}
	return l, b[backlog192LinkBytes:], nil
}
func (p *backlog192Store) save(raw []byte, rows, size uint64, level uint8) backlog192Link {
	id := sha256.Sum256(raw)
	if _, ok := p.nodes[id]; !ok {
		p.nodes[id] = raw
		p.writes += int64(len(raw))
	}
	return backlog192Link{id, rows, size, level}
}
func (p *backlog192Store) leaf(rows []chunkRef, width int) (backlog192Link, error) {
	if len(rows) == 0 || len(rows) > width {
		return backlog192Link{}, fmt.Errorf("leaf shape")
	}
	b := []byte{'L'}
	b = binary.LittleEndian.AppendUint16(b, uint16(len(rows)))
	var total uint64
	for _, r := range rows {
		id, e := hex.DecodeString(r.SHA256)
		if e != nil || len(id) != 32 || r.Length < 0 || r.Length > math.MaxUint32 {
			return backlog192Link{}, fmt.Errorf("row")
		}
		if total > math.MaxInt64-uint64(r.Length) {
			return backlog192Link{}, fmt.Errorf("sum")
		}
		total += uint64(r.Length)
		b = append(b, id...)
		b = binary.LittleEndian.AppendUint32(b, uint32(r.Length))
	}
	p.hashedRows += int64(len(rows))
	return p.save(b, uint64(len(rows)), total, 0), nil
}
func (p *backlog192Store) branch(a, b backlog192Link) (backlog192Link, error) {
	if a.level != b.level || a.level >= 32 || a.rows > uint64(maxManifestBin/36)-b.rows || a.size > math.MaxInt64-b.size {
		return backlog192Link{}, fmt.Errorf("branch")
	}
	raw := []byte{'B'}
	raw = backlog192EncodeLink(raw, a)
	raw = backlog192EncodeLink(raw, b)
	p.branchCreates++
	return p.save(raw, a.rows+b.rows, a.size+b.size, a.level+1), nil
}
func backlog192EncodeRoot(r backlog192Root) []byte {
	b := []byte("Z3F192")
	b = binary.LittleEndian.AppendUint16(b, uint16(r.width))
	b = binary.LittleEndian.AppendUint64(b, r.sealedRows)
	b = binary.LittleEndian.AppendUint64(b, r.rows)
	b = binary.LittleEndian.AppendUint64(b, r.size)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(r.meta)))
	b = binary.LittleEndian.AppendUint16(b, uint16(len(r.sealed)))
	b = binary.LittleEndian.AppendUint16(b, uint16(len(r.tail)))
	b = append(b, r.meta...)
	for _, l := range append(slices.Clone(r.sealed), r.tail...) {
		b = backlog192EncodeLink(b, l)
	}
	return b
}
func backlog192DecodeRoot(raw []byte, id [32]byte) (r backlog192Root, err error) {
	const h = 40
	if sha256.Sum256(raw) != id || len(raw) < h || !bytes.Equal(raw[:6], []byte("Z3F192")) {
		return r, fmt.Errorf("root proof")
	}
	r.width = int(binary.LittleEndian.Uint16(raw[6:8]))
	r.sealedRows = binary.LittleEndian.Uint64(raw[8:16])
	r.rows = binary.LittleEndian.Uint64(raw[16:24])
	r.size = binary.LittleEndian.Uint64(raw[24:32])
	nm := int(binary.LittleEndian.Uint32(raw[32:36]))
	ns := int(binary.LittleEndian.Uint16(raw[36:38]))
	nt := int(binary.LittleEndian.Uint16(raw[38:40]))
	if r.width < 1 || r.width > 256 || r.rows > uint64(maxManifestBin/36) || r.size > math.MaxInt64 || r.sealedRows > r.rows || nm < 0 || nm > len(raw)-h || ns > 32 || nt > (r.width+appendMaxPieces)/r.width+2 || len(raw)-h-nm != (ns+nt)*backlog192LinkBytes {
		return r, fmt.Errorf("root bounds")
	}
	r.meta = bytes.Clone(raw[h : h+nm])
	rest := raw[h+nm:]
	var rowCount, sizeCount, sealedCount uint64
	prevLevel := 33
	for i := 0; i < ns+nt; i++ {
		var l backlog192Link
		l, rest, err = backlog192DecodeLink(rest)
		if err != nil {
			return r, err
		}
		if rowCount > uint64(maxManifestBin/36)-l.rows || sizeCount > math.MaxInt64-l.size {
			return r, fmt.Errorf("root aggregate")
		}
		rowCount += l.rows
		sizeCount += l.size
		if i < ns {
			if int(l.level) >= prevLevel || l.rows != uint64(r.width)<<l.level {
				return r, fmt.Errorf("forest order")
			}
			prevLevel = int(l.level)
			sealedCount += l.rows
			r.sealed = append(r.sealed, l)
		} else {
			if l.level != 0 || l.rows > uint64(r.width) {
				return r, fmt.Errorf("tail shape")
			}
			r.tail = append(r.tail, l)
		}
	}
	if rowCount != r.rows || sizeCount != r.size || sealedCount != r.sealedRows || len(rest) != 0 {
		return r, fmt.Errorf("root totals")
	}
	return r, nil
}

// advance accepts only the mutable suffix after the previously sealed rows.
// Earlier links are taken from the verified prior root, never a caller claim.
func (p *backlog192Store) advance(prior backlog192Root, meta []byte, suffix []chunkRef, stable uint64) (backlog192Root, error) {
	out := backlog192Root{width: prior.width, sealed: slices.Clone(prior.sealed), sealedRows: prior.sealedRows, meta: bytes.Clone(meta)}
	if stable < prior.sealedRows || stable > prior.sealedRows+uint64(len(suffix)) {
		return out, fmt.Errorf("stable count")
	}
	seal := int((stable-prior.sealedRows)/uint64(out.width)) * out.width
	for i := 0; i < seal; i += out.width {
		n, e := p.leaf(suffix[i:i+out.width], out.width)
		if e != nil {
			return out, e
		}
		for len(out.sealed) > 0 && out.sealed[len(out.sealed)-1].level == n.level {
			n, e = p.branch(out.sealed[len(out.sealed)-1], n)
			if e != nil {
				return out, e
			}
			out.sealed = out.sealed[:len(out.sealed)-1]
		}
		out.sealed = append(out.sealed, n)
	}
	out.sealedRows += uint64(seal)
	for i := seal; i < len(suffix); i += out.width {
		n, e := p.leaf(suffix[i:min(i+out.width, len(suffix))], out.width)
		if e != nil {
			return out, e
		}
		out.tail = append(out.tail, n)
	}
	for _, l := range append(slices.Clone(out.sealed), out.tail...) {
		if out.rows > uint64(maxManifestBin/36)-l.rows || out.size > math.MaxInt64-l.size {
			return out, fmt.Errorf("advance aggregates")
		}
		out.rows += l.rows
		out.size += l.size
	}
	return out, nil
}
func (p *backlog192Store) load(l backlog192Link) ([]byte, error) {
	b, ok := p.nodes[l.id]
	p.readNodes++
	if !ok || len(b) == 0 || sha256.Sum256(b) != l.id {
		return nil, fmt.Errorf("node proof")
	}
	return b, nil
}
func (p *backlog192Store) children(l backlog192Link, b []byte) (a, c backlog192Link, err error) {
	if l.level == 0 || len(b) != 1+2*backlog192LinkBytes || b[0] != 'B' {
		return a, c, fmt.Errorf("branch shape")
	}
	a, rest, err := backlog192DecodeLink(b[1:])
	if err != nil {
		return a, c, err
	}
	c, rest, err = backlog192DecodeLink(rest)
	if err != nil {
		return a, c, err
	}
	if len(rest) != 0 || a.level != l.level-1 || c.level != l.level-1 || a.rows+c.rows != l.rows || a.size > math.MaxInt64-c.size || a.size+c.size != l.size {
		return a, c, fmt.Errorf("branch aggregate")
	}
	return a, c, nil
}
func (p *backlog192Store) rows(l backlog192Link, width int) ([]chunkRef, error) {
	b, e := p.load(l)
	if e != nil {
		return nil, e
	}
	if l.level == 0 {
		if len(b) < 3 || b[0] != 'L' || int(binary.LittleEndian.Uint16(b[1:3])) != int(l.rows) || l.rows > uint64(width) || len(b) != 3+36*int(l.rows) {
			return nil, fmt.Errorf("leaf shape")
		}
		out := make([]chunkRef, 0, int(l.rows))
		var total uint64
		for b = b[3:]; len(b) > 0; b = b[36:] {
			n := binary.LittleEndian.Uint32(b[32:36])
			total += uint64(n)
			out = append(out, chunkRef{SHA256: hex.EncodeToString(b[:32]), Length: int64(n)})
		}
		if total != l.size {
			return nil, fmt.Errorf("leaf length")
		}
		return out, nil
	}
	a, c, e := p.children(l, b)
	if e != nil {
		return nil, e
	}
	x, e := p.rows(a, width)
	if e != nil {
		return nil, e
	}
	y, e := p.rows(c, width)
	if e != nil {
		return nil, e
	}
	return append(x, y...), nil
}
func (p *backlog192Store) all(r backlog192Root) ([]chunkRef, error) {
	out := make([]chunkRef, 0, int(r.rows))
	for _, l := range append(slices.Clone(r.sealed), r.tail...) {
		v, e := p.rows(l, r.width)
		if e != nil {
			return nil, e
		}
		out = append(out, v...)
	}
	if uint64(len(out)) != r.rows {
		return nil, fmt.Errorf("row total")
	}
	return out, nil
}
func (p *backlog192Store) seek(r backlog192Root, off uint64) (chunkRef, uint64, error) {
	if off >= r.size {
		return chunkRef{}, 0, fmt.Errorf("range")
	}
	var l backlog192Link
	for _, x := range append(slices.Clone(r.sealed), r.tail...) {
		if off < x.size {
			l = x
			break
		}
		off -= x.size
	}
	for l.level > 0 {
		b, e := p.load(l)
		if e != nil {
			return chunkRef{}, 0, e
		}
		a, c, e := p.children(l, b)
		if e != nil {
			return chunkRef{}, 0, e
		}
		if off < a.size {
			l = a
		} else {
			off -= a.size
			l = c
		}
	}
	rows, e := p.rows(l, r.width)
	if e != nil {
		return chunkRef{}, 0, e
	}
	for _, x := range rows {
		if off < uint64(x.Length) {
			return x, off, nil
		}
		off -= uint64(x.Length)
	}
	return chunkRef{}, 0, fmt.Errorf("seek totals")
}

// Retain only nodes reachable from the current and explicitly held roots.
// This is reference-map garbage collection, not a native deletion path.
func (p *backlog192Store) retain(roots ...backlog192Root) error {
	live := map[[32]byte]bool{}
	var mark func(backlog192Link) error
	mark = func(l backlog192Link) error {
		if live[l.id] {
			return nil
		}
		b, e := p.load(l)
		if e != nil {
			return e
		}
		live[l.id] = true
		if l.level == 0 {
			return nil
		}
		a, c, e := p.children(l, b)
		if e != nil {
			return e
		}
		if e = mark(a); e != nil {
			return e
		}
		return mark(c)
	}
	for _, r := range roots {
		for _, l := range append(slices.Clone(r.sealed), r.tail...) {
			if e := mark(l); e != nil {
				return e
			}
		}
	}
	for id := range p.nodes {
		if !live[id] {
			delete(p.nodes, id)
		}
	}
	return nil
}
func TestBacklogManifest192Incremental(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, fam := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, fam))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{8 << 20, 128 << 20} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(fam), size), func(t *testing.T) {
				const steps = 128
				body := make([]byte, size+steps*2048)
				for off := 0; off < len(body); {
					off += copy(body[off:], raw)
				}
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				p := backlog192Store{nodes: map[[32]byte][]byte{}}
				current := backlog192Root{width: 16}
				var prior []chunkRef
				var nativeRows, nativeBytes, rootWrites int64
				var held backlog192Root
				var heldRows []chunkRef
				rng := rand.New(rand.NewPCG(192, 7))
				feed := func(off, n, i int) {
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(off), size: int64(n), id: fmt.Sprint(i)}, bytes.NewReader(body[off:off+n]))
					done()
					if e != nil {
						t.Fatal(e)
					}
					m, b, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					st := s.appendStates.get(o.manifestSHA256)
					if st == nil {
						t.Fatal("state")
					}
					nativeRows += int64(len(m.Chunks))
					nativeBytes += int64(len(b))
					if current.sealedRows > 0 && !slices.Equal(prior[:current.sealedRows], m.Chunks[:current.sealedRows]) {
						t.Fatal("native stable promise")
					}
					meta := m
					meta.Chunks = nil
					hdr, e := json.Marshal(meta)
					if e != nil {
						t.Fatal(e)
					}
					r, e := p.advance(current, hdr, m.Chunks[current.sealedRows:], uint64(st.stable))
					if e != nil {
						t.Fatal(e)
					}
					encoded := backlog192EncodeRoot(r)
					rootWrites += int64(len(encoded))
					current, e = backlog192DecodeRoot(encoded, sha256.Sum256(encoded))
					if e != nil {
						t.Fatal(e)
					}
					got, e := p.all(current)
					if e != nil || !slices.Equal(got, m.Chunks) {
						t.Fatal("exact rows", e)
					}
					if !bytes.Equal(current.meta, hdr) || current.size != uint64(m.TotalLength) {
						t.Fatal("metadata")
					}
					for range 16 {
						off := rng.Uint64N(current.size)
						wantOff := off
						var want chunkRef
						for _, r := range m.Chunks {
							if wantOff < uint64(r.Length) {
								want = r
								break
							}
							wantOff -= uint64(r.Length)
						}
						got, gotOff, e := p.seek(current, off)
						if e != nil || got != want || gotOff != wantOff {
							t.Fatal("seek", off, e)
						}
					}
					prior = m.Chunks
					if i == 64 {
						held = current
						heldRows = slices.Clone(m.Chunks)
					}
					if e = p.retain(current, held); e != nil {
						t.Fatal(e)
					}
				}
				feed(0, size, 0)
				off := size
				for i := 1; i <= steps; i++ {
					n := 256 + (i%8)*256
					feed(off, n, i)
					off += n
				}
				if got, e := p.all(held); e != nil || !slices.Equal(got, heldRows) {
					t.Fatal("held prefix", e)
				}
				t.Logf("family=%s size=%d native_rows_reencoded=%d forest_rows_hashed=%d native_write=%d forest_node_write=%d root_write=%d branches_created=%d unique_nodes=%d", filepath.Base(fam), size, nativeRows, p.hashedRows, nativeBytes, p.writes, rootWrites, p.branchCreates, len(p.nodes))
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				_, m, e := s.headServed("b", "log")
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(off))
				if e != nil || !bytes.Equal(got, body[:off]) {
					t.Fatal("reopen", e)
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}
